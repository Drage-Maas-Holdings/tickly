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
    def __init__(self, api_url, web_url, requester_token, staff_token):
        self.api_url = api_url
        self.web_url = web_url
        self.requester_token = requester_token
        self.staff_token = staff_token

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
    procs = []
    try:
        api_log = tmp_path / "api.log"
        api_log_file = api_log.open("w")
        api = subprocess.Popen(
            [str(api_binary)],
            env={
                **os.environ,
                "LISTEN": f"127.0.0.1:{api_port}",
                "DATABASE_PATH": str(tmp_path / "tickly.db"),
                "REQUESTER_TOKEN": requester_token,
                "STAFF_TOKEN": staff_token,
            },
            stdout=api_log_file,
            stderr=subprocess.STDOUT,
        )
        procs.append(api)
        wait_until_healthy(f"http://127.0.0.1:{api_port}/healthz", api, api_log)

        web_log = tmp_path / "web.log"
        web_log_file = web_log.open("w")
        web = subprocess.Popen(
            [str(web_binary)],
            env={
                **os.environ,
                "LISTEN": f"127.0.0.1:{web_port}",
                "API_URL": f"http://127.0.0.1:{api_port}",
                "STAFF_TOKEN": staff_token,
            },
            stdout=web_log_file,
            stderr=subprocess.STDOUT,
        )
        procs.append(web)
        wait_until_healthy(f"http://127.0.0.1:{web_port}/healthz", web, web_log)

        yield Servers(f"http://127.0.0.1:{api_port}", f"http://127.0.0.1:{web_port}", requester_token, staff_token)
    finally:
        for proc in procs:
            proc.terminate()
        for proc in procs:
            try:
                proc.wait(timeout=10)
            except subprocess.TimeoutExpired:
                proc.kill()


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


def pick_filters(page, team):
    page.select_option("select[name=team]", team)
    expect(page.locator("#view")).not_to_contain_text("Cannot sign in")


def wait_for_rows(page, count):
    expect(page.locator("#view tbody tr")).to_have_count(count)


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
    page.select_option("select[name=priority]", priority)
    wait_for_rows(page, 1)


@when("I turn on My tickets")
def turned_on_mine(page):
    page.locator("input[name=mine]").check()
    wait_for_rows(page, 1)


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
    page.select_option("select[name=team]", team)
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
    assert page.locator("select[name=team]").input_value() == team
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


@then("the board and the filter are still there")
def board_and_filter_kept(page):
    assert "view=board" in page.url
    expect(page.locator(".board")).to_be_visible()
    expect(page.locator("select[name=status]")).to_have_count(0)
    assert page.locator("select[name=team]").input_value() == "Field support"
    expect(page.locator('section[data-column="triaged"]')).to_contain_text("Printer jams")


@then("its ticket page opens")
def clicked_ticket_page(page, scenario):
    expect(page.locator("main")).to_contain_text(scenario["clicked"])
    expect(page).to_have_url(re.compile(r".*/tickets/\d+$"))
