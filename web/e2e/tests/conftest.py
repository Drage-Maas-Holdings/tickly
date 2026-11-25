# Fixtures and steps for the staff web screen's Playwright scenarios. Each scenario gets its
# own API and web screen on free ports, with a temporary SQLite file, so the data a scenario
# seeds is all the screen sees.
import json
import os
import random
import re
import secrets
import socket
import subprocess
import time
import urllib.request
from pathlib import Path

import pytest
from playwright.sync_api import expect
from pytest_bdd import given, parsers, then, when

HERE = Path(__file__).resolve()
REPO = HERE.parents[3]


def free_port():
    """A free port on 127.0.0.1, outside the 8100 to 8999 range dev servers use."""
    for _ in range(50):
        port = random.randint(18000, 19999)
        with socket.socket() as probe:
            try:
                probe.bind(("127.0.0.1", port))
            except OSError:
                continue
        return port
    raise RuntimeError("no free port in 18000 to 19999")


def wait_until_healthy(url, proc, log_path, seconds=15):
    deadline = time.monotonic() + seconds
    while time.monotonic() < deadline:
        if proc.poll() is not None:
            raise RuntimeError(f"{url} exited with {proc.returncode}:\n{Path(log_path).read_text()}")
        try:
            with urllib.request.urlopen(url, timeout=1) as response:
                if response.status == 200:
                    return
        except OSError:
            time.sleep(0.1)
    raise RuntimeError(f"{url} did not answer in {seconds}s:\n{Path(log_path).read_text()}")


@pytest.fixture(scope="session")
def binaries(tmp_path_factory):
    """Build the API and the web screen once for the whole run."""
    out = tmp_path_factory.mktemp("bin")
    api = out / "api"
    web = out / "web"
    subprocess.run(["go", "build", "-o", str(api), "./cmd/server"], cwd=REPO / "backend", check=True)
    subprocess.run(["go", "build", "-o", str(web), "./cmd/web"], cwd=REPO / "web", check=True)
    return api, web


class Servers:
    """The API and the screen a scenario drives. The API can be stopped and started again on
    the same port and database, so a scenario can take it away and bring it back."""

    def __init__(self, api_url, web_url, requester_token, staff_token):
        self.api_url = api_url
        self.web_url = web_url
        self.requester_token = requester_token
        self.staff_token = staff_token

    def start_api(self, binary, env, log_path):
        """Start the API and wait until it answers, appending to the same log."""
        self.api_binary = binary
        self.api_env = env
        self.api_log = Path(log_path)
        self.api_log_file = self.api_log.open("a")
        self.api_process = subprocess.Popen(
            [str(binary)],
            env=env,
            stdout=self.api_log_file,
            stderr=subprocess.STDOUT,
        )
        wait_until_healthy(f"{self.api_url}/healthz", self.api_process, self.api_log)

    def stop_api(self):
        """Stop the API, so the screen's next poll cannot reach it."""
        if self.api_process.poll() is None:
            self.api_process.terminate()
            try:
                self.api_process.wait(timeout=10)
            except subprocess.TimeoutExpired:
                self.api_process.kill()
        self.api_log_file.close()

    def restart_api(self):
        """Start the API again on the same port and the same SQLite file."""
        self.start_api(self.api_binary, self.api_env, self.api_log)

    def get(self, path, token):
        request = urllib.request.Request(
            self.api_url + path,
            headers={"Authorization": f"Bearer {token}"},
        )
        with urllib.request.urlopen(request) as response:
            return json.load(response)

    def post(self, path, token, body):
        request = urllib.request.Request(
            self.api_url + path,
            data=json.dumps(body).encode(),
            headers={"Authorization": f"Bearer {token}", "Content-Type": "application/json"},
            method="POST",
        )
        with urllib.request.urlopen(request) as response:
            return json.load(response)

    def create_ticket(self, subject, category, priority, description=""):
        ticket = self.post(
            "/v1/tickets",
            self.requester_token,
            {"subject": subject, "description": description, "category": category, "priority": priority},
        )
        return ticket["id"]

    def assign_to_me(self, ticket_id):
        self.post(f"/v1/staff/tickets/{ticket_id}/assign", self.staff_token, {})

    def move(self, ticket_id, to, note=""):
        return self.post(
            f"/v1/staff/tickets/{ticket_id}/transitions", self.staff_token, {"to": to, "note": note}
        )

    def close_ticket(self, ticket_id):
        self.assign_to_me(ticket_id)
        self.move(ticket_id, "in_progress")
        self.move(ticket_id, "resolved", "Replaced the laptop.")
        self.move(ticket_id, "closed")


@pytest.fixture
def servers(binaries, tmp_path):
    api_binary, web_binary = binaries
    api_port = free_port()
    web_port = free_port()
    requester_token = secrets.token_hex(16)
    staff_token = secrets.token_hex(16)
    servers = Servers(
        f"http://127.0.0.1:{api_port}",
        f"http://127.0.0.1:{web_port}",
        requester_token,
        staff_token,
    )
    web = None
    try:
        servers.start_api(
            api_binary,
            {
                **os.environ,
                "LISTEN": f"127.0.0.1:{api_port}",
                "DATABASE_PATH": str(tmp_path / "tickly.db"),
                "REQUESTER_TOKEN": requester_token,
                "STAFF_TOKEN": staff_token,
            },
            tmp_path / "api.log",
        )

        web_log = tmp_path / "web.log"
        web_log_file = web_log.open("w")
        web = subprocess.Popen(
            [str(web_binary)],
            env={
                **os.environ,
                "LISTEN": f"127.0.0.1:{web_port}",
                "API_URL": servers.api_url,
                "STAFF_TOKEN": staff_token,
            },
            stdout=web_log_file,
            stderr=subprocess.STDOUT,
        )
        wait_until_healthy(f"{servers.web_url}/healthz", web, web_log)

        yield servers
    finally:
        servers.stop_api()
        if web is not None:
            web.terminate()
            try:
                web.wait(timeout=10)
            except subprocess.TimeoutExpired:
                web.kill()


@pytest.fixture
def scenario():
    return {}


def open_screen(page, servers):
    page.goto(servers.web_url)


def open_ticket_page(page, servers, ticket_id):
    page.goto(f"{servers.web_url}/tickets/{ticket_id}")
    page.wait_for_load_state()


def wait_for_settle(page):
    """htmx binds swapped content only after its settle window, so wait before acting on it."""
    expect(page.locator("#ticket")).not_to_have_class(re.compile(r"\bhtmx-settling\b"))


def press(page, label):
    """Press a move button and wait for its answer to land before the next step acts."""
    with page.expect_response(lambda response: response.url.endswith("/moves")) as answer:
        page.get_by_role("button", name=label).click()
    answer.value.finished()


def menu(page, name):
    """The filter pill's menu whose icon is labelled name."""
    # By CSS, not role: the board hides the Status menu with visibility, which takes it out
    # of the accessibility tree.
    return page.locator(f'#filters .menu:has(> .menu-trigger[aria-label="{name}"])')


def choice(page, name, text):
    """The radio for one choice in a pill menu. CSS finds it while the menu is closed, which
    a role query does not."""
    label = menu(page, name).locator("label").filter(has_text=re.compile(rf"^\s*{re.escape(text)}\s*$"))
    return label.locator("input")


def pick(page, name, text):
    """Hover a pill icon to open its menu, then pick a choice and wait for the view's answer.
    The pick swaps the view and the pill, so wait for the swap to settle too."""
    menu(page, name).locator(".menu-trigger").hover()
    with page.expect_response(lambda response: response.request.method == "GET" and "/rows" not in response.url) as answer:
        choice(page, name, text).click()
    answer.value.finished()
    expect(page.locator("#view")).not_to_have_class(re.compile(r"\bhtmx-(request|settling)\b"))
    expect(choice(page, name, text)).to_be_checked()


def pick_filters(page, team):
    pick(page, "Team", team)
    expect(page.locator("#view")).not_to_contain_text("Cannot sign in")


def wait_for_rows(page, count):
    expect(page.locator("#view tbody tr")).to_have_count(count)


def column_number(page, name):
    """The 1-based position of a list column, from its header's text."""
    headers = page.locator("#view thead th")
    names = [headers.nth(i).text_content().strip() for i in range(headers.count())]
    return names.index(name) + 1


@given(
    parsers.parse(
        'the tickets "{first}" ({first_category}, {first_priority}) and "{second}" ({second_category}, {second_priority})'
    )
)
def two_tickets(servers, scenario, first, first_category, first_priority, second, second_category, second_priority):
    scenario["first"] = first
    scenario["second"] = second
    scenario[first] = servers.create_ticket(first, first_category.lower(), first_priority.lower())
    scenario[second] = servers.create_ticket(second, second_category.lower(), second_priority.lower())


@given(
    parsers.parse('a ticket "{subject}" ({category}, {priority}) described as "{description}"')
)
def one_ticket(servers, scenario, subject, category, priority, description):
    scenario[subject] = servers.create_ticket(subject, category.lower(), priority.lower(), description)
    scenario["ticket"] = scenario[subject]


@given("its ticket page is open")
def its_ticket_page_open(page, servers, scenario):
    open_ticket_page(page, servers, scenario["ticket"])


@when("I open its ticket page")
def opened_its_ticket_page(page, servers, scenario):
    open_ticket_page(page, servers, scenario["ticket"])


@when(parsers.parse('I type "{note}" and press Resolve'))
def typed_note_and_pressed_resolve(page, note):
    page.fill("#ticket textarea[name=note]", note)
    press(page, "Resolve")


@when(parsers.parse("I press {label}"))
def pressed_move(page, label):
    press(page, label)


@when("the ticket is assigned through the API")
def assigned_through_the_api(servers, scenario):
    servers.assign_to_me(scenario["ticket"])


@then(parsers.parse("the ticket page shows {status}"))
def ticket_page_shows_status(page, status):
    expect(page.locator("#ticket .status")).to_have_text(status)
    wait_for_settle(page)


@then(parsers.parse("the requester's timeline lists Assigned, In progress, Resolved and Closed"))
def requester_timeline(servers, scenario):
    ticket = servers.get(f"/v1/tickets/{scenario['ticket']}", servers.requester_token)
    statuses = [event["status"] for event in ticket["events"]]
    assert statuses[-4:] == ["assigned", "in_progress", "resolved", "closed"], statuses


@then("I see the API's reason and the status Assigned")
def reason_and_status(page):
    expect(page.locator("#ticket .reason")).to_have_text("Conflict: the move is not allowed")
    expect(page.locator("#ticket .status")).to_have_text("Assigned")
    wait_for_settle(page)


@given(parsers.parse('"{subject}" is assigned to Demo staff'))
def assigned_to_me(servers, scenario, subject):
    servers.assign_to_me(scenario[subject])


@given(
    parsers.parse(
        '"{first}" ({first_category}) {first_status}, "{second}" ({second_category}) {second_status} and "{third}" ({third_category}) {third_status}'
    )
)
def three_tickets_in_statuses(
    servers,
    scenario,
    first,
    first_category,
    first_status,
    second,
    second_category,
    second_status,
    third,
    third_category,
    third_status,
):
    for subject, category, status in (
        (first, first_category, first_status),
        (second, second_category, second_status),
        (third, third_category, third_status),
    ):
        ticket_id = servers.create_ticket(subject, category.lower(), "medium")
        scenario[subject] = ticket_id
        if status == "assigned":
            servers.assign_to_me(ticket_id)
        elif status == "closed":
            servers.close_ticket(ticket_id)


@given(parsers.parse("I picked team {team}"))
def picked_team(page, servers, team):
    open_screen(page, servers)
    pick_filters(page, team)


@when("I open the screen")
def opened_screen(page, servers):
    open_screen(page, servers)


@when(parsers.parse("I pick team {team} and priority {priority}"))
def picked_filters(page, team, priority):
    pick_filters(page, team)
    pick(page, "Priority", priority)
    wait_for_rows(page, 1)


@when("I turn on My tickets")
def turned_on_mine(page):
    pick(page, "My tickets", "My tickets")
    expect(choice(page, "My tickets", "My tickets")).to_be_checked()
    wait_for_rows(page, 1)


@when(parsers.parse("I pick team {team}"))
def picked_team(page, team):
    pick(page, "Team", team)
    expect(page.locator("#view")).not_to_contain_text("Cannot sign in")


@when(parsers.parse("I pick team {team} and status {status}"))
def picked_team_and_status(page, team, status):
    pick(page, "Team", team)
    pick(page, "Status", status)
    wait_for_rows(page, 1)


@then(parsers.parse('the toolbar reads "{count}"'))
def toolbar_reads(page, count):
    expect(page.locator(".toolbar")).to_contain_text(count)


@then(parsers.parse("the address has {query}"))
def address_has(page, query):
    assert query in page.url, page.url


@then("Clear filters shows")
def clear_filters_shows(page):
    expect(page.locator(".filters").get_by_role("link", name="Clear filters")).to_be_visible()


@then("Clear filters is gone")
def clear_filters_gone(page):
    expect(page.get_by_role("link", name="Clear filters")).to_have_count(0)


@then("no Apply button shows")
def no_apply_button(page):
    expect(page.get_by_role("button", name="Apply")).to_have_count(0)


@when("I switch to Board")
def switched_to_board(page, scenario):
    scenario["team_x"] = menu(page, "Team").bounding_box()["x"]
    page.get_by_role("link", name="Board").click()
    expect(page.locator(".board")).to_be_visible()
    expect(page.locator("#view")).not_to_have_class(re.compile(r"\bhtmx-settling\b"))


@when("I clear the filters")
def cleared_the_filters(page):
    page.locator(".filters").get_by_role("link", name="Clear filters").click()


@then(parsers.parse("the Team filter reads {team}"))
def team_filter_reads(page, team):
    expect(choice(page, "Team", team)).to_be_checked()


@then("the board still shows")
def board_still_shows(page):
    expect(page.locator(".board")).to_be_visible()


@then("the Status filter is hidden")
def status_filter_hidden(page):
    status = menu(page, "Status")
    expect(status).to_have_count(1)
    expect(status).to_have_css("visibility", "hidden")


@then("the Team filter has not moved")
def team_filter_has_not_moved(page, scenario):
    moved = menu(page, "Team").bounding_box()["x"] - scenario["team_x"]
    assert abs(moved) < 1, f"the Team filter moved {moved}px"


@when(parsers.parse('I click the Team cell of the "{subject}" row'))
def clicked_the_team_cell(page, scenario, subject):
    scenario["clicked"] = subject
    column = column_number(page, "Team")
    row = page.locator("#view tbody tr", has_text=subject).first
    box = row.locator(f"td:nth-child({column})").bounding_box()
    page.mouse.click(box["x"] + box["width"] / 2, box["y"] + box["height"] / 2)
    page.wait_for_load_state()


@when("I focus the first row's link")
def focused_first_row_link(page):
    page.locator("#view tbody tr").first.get_by_role("link").focus()


@then("the first row's background is the raised surface")
def first_row_background(page):
    expect(page.locator("#view tbody tr").first).to_have_css("background-color", "rgb(31, 31, 35)")


@when(parsers.parse("I open the screen at {width:d} pixels wide"))
def opened_narrow(page, servers, width):
    page.set_viewport_size({"width": width, "height": 900})
    open_screen(page, servers)


@then("the row's subject sits above its status pill and reference, and the table header is hidden")
def stacked_row(page):
    row = page.locator("#view tbody tr").first
    subject = row.locator(f"td:nth-child({column_number(page, 'Subject')})").bounding_box()
    status = row.locator(f"td:nth-child({column_number(page, 'Status')})").bounding_box()
    reference = row.locator(f"td:nth-child({column_number(page, 'Reference')})").bounding_box()
    assert subject and status and reference, (subject, status, reference)
    assert subject["y"] < status["y"], (subject, status)
    assert subject["y"] < reference["y"], (subject, reference)
    expect(page.locator("#view thead")).to_be_hidden()


@when(parsers.parse('I click "{subject}"'))
def clicked_row(page, scenario, subject):
    scenario["clicked"] = subject
    page.get_by_role("link", name=subject).click()
    page.wait_for_load_state()


@when(parsers.parse("I switch to Board and pick team {team}"))
def switched_to_board_and_picked(page, servers, team):
    open_screen(page, servers)
    page.get_by_role("link", name="Board").click()
    expect(page.locator(".board")).to_be_visible()
    # htmx binds the swapped view's triggers when it settles, so wait for that before
    # picking a filter.
    expect(page.locator("#view")).not_to_have_class(re.compile(r"\bhtmx-settling\b"))
    pick(page, "Team", team)
    expect(page.locator(".board .card")).to_have_count(1)


@when(parsers.parse('I search for "{ref}"'))
def searched(page, ref):
    page.fill("input[name=ref]", ref)
    page.press("input[name=ref]", "Enter")
    page.wait_for_load_state()


@when("I reload")
def reloaded(page):
    page.reload()
    page.wait_for_load_state()


@then(parsers.parse("I see {newest} above {oldest} with their subjects, statuses, teams and priorities"))
def list_order(page, newest, oldest):
    rows = page.locator("#view tbody tr")
    expect(rows).to_have_count(2)
    first, second = rows.all_inner_texts()
    assert newest in first and oldest in second
    for text in (first, second):
        assert "Triaged" in text
    assert "Cannot sign in" in first and "Service desk" in first and "Low" in first
    assert "Printer jams" in second and "Field support" in second and "High" in second


@then(parsers.parse('I see "{subject}" and not "{other}"'))
def narrowed_list(page, subject, other):
    expect(page.locator("#view")).to_contain_text(subject)
    expect(page.locator("#view")).not_to_contain_text(other)


@then(parsers.parse('I see only "{subject}"'))
def only_row(page, subject):
    wait_for_rows(page, 1)
    expect(page.locator("#view")).to_contain_text(subject)


@then(parsers.parse('the filter still shows {team} and only "{subject}" shows'))
def filter_kept(page, team, subject):
    expect(choice(page, "Team", team)).to_be_checked()
    wait_for_rows(page, 1)
    expect(page.locator("#view")).to_contain_text(subject)
    expect(page.locator("#view")).not_to_contain_text("Cannot sign in")


@then(parsers.parse("I see its description and its Submitted and Triaged events"))
def ticket_page_details(page):
    expect(page.locator("main")).to_contain_text("The printer on the second floor jams every morning")
    timeline = page.locator("#timeline")
    expect(timeline).to_contain_text("Submitted")
    expect(timeline).to_contain_text("Triaged")


@then(parsers.parse('I see the "{subject}" ticket page'))
def ticket_page(page, subject):
    expect(page.locator("main")).to_contain_text(subject)
    expect(page).to_have_url(re.compile(r".*/tickets/1$"))


@then(parsers.parse('"{subject}" is in the Triaged column and the other two do not show'))
def triaged_column(page, subject):
    expect(page.locator('section[data-column="triaged"]')).to_contain_text(subject)
    expect(page.locator("#view")).not_to_contain_text("Cannot sign in")
    expect(page.locator("#view")).not_to_contain_text("Old laptop")


@then("each column's bottom is within 2 px of the window's bottom")
def columns_reach_the_bottom(page):
    height = page.evaluate("window.innerHeight")
    bottoms = page.locator(".board .column").evaluate_all(
        "columns => columns.map(column => column.getBoundingClientRect().bottom)"
    )
    assert len(bottoms) == 4, bottoms
    for bottom in bottoms:
        assert abs(bottom - height) <= 2, (bottom, height)


@given("15 triaged tickets and the board open")
def fifteen_triaged_tickets_and_board(page, servers):
    for number in range(1, 16):
        servers.create_ticket(f"Ticket {number}", "hardware", "medium")
    open_screen(page, servers)
    page.get_by_role("link", name="Board").click()
    expect(page.locator(".board")).to_be_visible()
    expect(page.locator("#view")).not_to_have_class(re.compile(r"\bhtmx-settling\b"))
    expect(page.locator('section[data-column="triaged"] .card')).to_have_count(15)


@when("I scroll the Triaged column down 300 px and focus a card link")
def scrolled_column_and_focused_card(page, scenario):
    column = page.locator('section[data-column="triaged"]')
    column.evaluate("column => column.scrollTop = 300")
    assert column.evaluate("column => column.scrollTop") == 300
    link = column.locator("a.card").nth(4)
    link.focus()
    scenario["focused"] = link.get_attribute("id")
    assert scenario["focused"], "the focused card link has no id"
    assert column.evaluate("column => column.scrollTop") == 300, "focusing the link moved the column"


@when("12 seconds pass")
def twelve_seconds_pass(page):
    page.wait_for_timeout(12000)


@then("the column's scrollTop is still 300 and the same link has focus")
def column_kept_its_place(page, scenario):
    scroll = page.locator('section[data-column="triaged"]').evaluate("column => column.scrollTop")
    assert scroll == 300, scroll
    focused = page.evaluate("document.activeElement && document.activeElement.id")
    assert focused == scenario["focused"], (focused, scenario["focused"])


@when("I focus the Team filter")
def focused_team_filter(page, scenario):
    scenario["rows_requests"] = []
    page.on(
        "request",
        lambda request: scenario["rows_requests"].append(request.url) if "/rows" in request.url else None,
    )
    menu(page, "Team").get_by_role("button", name="Team", exact=True).focus()
    assert page.evaluate("!!document.activeElement.closest('#filters')")


@then('no "/rows" request was sent')
def no_rows_request(scenario):
    assert scenario["rows_requests"] == [], scenario["rows_requests"]


@then("the board and the filter are still there")
def board_and_filter_kept(page):
    assert "view=board" in page.url
    expect(page.locator(".board")).to_be_visible()
    expect(menu(page, "Status")).to_have_css("visibility", "hidden")
    expect(choice(page, "Team", "Field support")).to_be_checked()
    expect(page.locator('section[data-column="triaged"]')).to_contain_text("Printer jams")


@then("its ticket page opens")
def clicked_ticket_page(page, scenario):
    expect(page.locator("main")).to_contain_text(scenario["clicked"])
    expect(page).to_have_url(re.compile(r".*/tickets/\d+$"))


@given(parsers.parse("the list is open with team {team}"))
def list_open_with_team(page, servers, team):
    open_screen(page, servers)
    pick_filters(page, team)


@given("the list is open")
def list_open(page, servers):
    servers.create_ticket("Printer jams", "hardware", "high")
    open_screen(page, servers)
    expect(page.locator("#view tbody tr")).to_have_count(1)


@given(parsers.parse('the badge reads "{badge}" with team {team} picked'))
def badge_with_team(page, servers, badge, team):
    open_screen(page, servers)
    pick_filters(page, team)
    servers.create_ticket("Printer jams", "hardware", "high")
    expect(page.locator("#badge")).to_have_text(badge, timeout=12000)


@when(parsers.parse('a requester submits "{subject}" in {category} through the API'))
def submitted_through_the_api(servers, subject, category):
    servers.create_ticket(subject, category.lower(), "high")


@when("I click the badge")
def clicked_the_badge(page):
    page.get_by_role("link", name="1 new").click()
    page.wait_for_load_state()


@when("the API process stops")
def stopped_the_api(servers):
    servers.stop_api()


@when("it starts again on the same port and file")
def restarted_the_api(servers):
    servers.restart_api()


@then(parsers.parse('within 12 seconds "{subject}" is in the list and the badge reads "{badge}"'))
def new_ticket_in_the_list(page, subject, badge):
    expect(page.locator("#view")).to_contain_text(subject, timeout=12000)
    expect(page.locator("#badge")).to_have_text(badge, timeout=12000)


@then("no filter is picked and no badge shows")
def no_filter_and_no_badge(page):
    expect(choice(page, "Team", "All teams")).to_be_checked()
    expect(page.locator("#badge")).to_be_empty()


@then("within 12 seconds the banner shows and the rows stay")
def banner_shows_and_rows_stay(page):
    expect(page.locator("#banner")).to_contain_text("Cannot reach the API. Retrying.", timeout=12000)
    expect(page.locator("#view tbody tr")).to_have_count(1)


@then("within 12 seconds the banner is gone")
def banner_gone(page):
    expect(page.locator("#banner")).to_be_empty(timeout=12000)


@then(parsers.parse('"{message}" shows in the toolbar\'s search form, and 12 seconds later it still shows'))
def message_stays(page, message):
    slot = page.locator(".toolbar form.search .message")
    expect(slot).to_have_text(message)
    page.wait_for_timeout(12000)
    expect(slot).to_have_text(message)


@then('no "Find" button shows')
def no_find_button(page):
    expect(page.get_by_role("button", name="Find")).to_have_count(0)


@when("I use the slash shortcut")
def pressed_slash(page):
    page.keyboard.press("/")


@then("the search field has focus")
def search_field_has_focus(page):
    expect(page.locator("input[name=ref]")).to_be_focused()
