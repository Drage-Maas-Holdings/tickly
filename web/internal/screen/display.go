package screen

import (
	"fmt"
	"html/template"
	"strings"
	"time"
	"unicode"
)

// Display names for the statuses, teams and priorities the API returns and filters on.
// They are copies of the lists migration 0002 seeds, as DESIGN.md says.

// apiDownBanner is what the page says while it cannot reach the API.
const apiDownBanner = "Cannot reach the API. Retrying."

// statusNames maps a status key to its display name.
var statusNames = map[string]string{
	"submitted":   "Submitted",
	"triaged":     "Triaged",
	"assigned":    "Assigned",
	"in_progress": "In progress",
	"resolved":    "Resolved",
	"closed":      "Closed",
}

// statusOrder is the order the status filter lists them in, oldest state first.
var statusOrder = []string{"submitted", "triaged", "assigned", "in_progress", "resolved", "closed"}

// boardStatuses are the board's columns, in life order. Submitted and closed tickets have no
// column, so the board leaves them out.
var boardStatuses = []string{"triaged", "assigned", "in_progress", "resolved"}

// teamNames are the teams a ticket can belong to. The API filters on the name.
var teamNames = []string{"Service desk", "Field support", "Applications"}

// priorityNames are the priorities and their display names. The API filters on the key.
var priorityNames = []named{
	{Key: "low", Name: "Low"},
	{Key: "medium", Name: "Medium"},
	{Key: "high", Name: "High"},
}

// named is a key with the name the screen shows for it.
type named struct {
	Key  string
	Name string
}

// nextMove is the one move a ticket's status allows: the button's label and the status it
// asks for, and whether the move needs a resolution note.
type nextMove struct {
	Label string
	To    string
	Note  bool
}

// nextMoves mirrors store.CheckMove's allowed moves. Moves go forward one step at a time, and
// resolving needs a note. A submitted or closed ticket has no next move.
var nextMoves = map[string]nextMove{
	"triaged":     {Label: "Assign to me", To: "assigned"},
	"assigned":    {Label: "Start work", To: "in_progress"},
	"in_progress": {Label: "Resolve", To: "resolved", Note: true},
	"resolved":    {Label: "Close", To: "closed"},
}

// nextMoveFor returns the move a status allows, and whether there is one.
func nextMoveFor(status string) (nextMove, bool) {
	move, ok := nextMoves[status]
	return move, ok
}

// problemReason is how the screen shows an API refusal: the problem's title and detail, so
// the staff member sees what kind of refusal it was and why.
func problemReason(problem Problem) string {
	if problem.Title == "" {
		return problem.Detail
	}
	if problem.Detail == "" {
		return problem.Title
	}
	return problem.Title + ": " + problem.Detail
}

// statusName returns the display name for a status key, or the key itself when it is not
// one the screen knows.
func statusName(status string) string {
	if name, ok := statusNames[status]; ok {
		return name
	}
	return status
}

// priorityName returns the display name for a priority key, or the key itself.
func priorityName(priority string) string {
	for _, p := range priorityNames {
		if p.Key == priority {
			return p.Name
		}
	}
	return priority
}

// relativeTime is the one rule both clients use for a time that is not shown in full:
// "just now" under a minute, then minutes, hours and days, with no cut-off.
func relativeTime(now, at time.Time) string {
	elapsed := now.Sub(at)
	switch {
	case elapsed < time.Minute:
		return "just now"
	case elapsed < time.Hour:
		return fmt.Sprintf("%d min ago", int(elapsed/time.Minute))
	case elapsed < 24*time.Hour:
		return fmt.Sprintf("%d h ago", int(elapsed/time.Hour))
	default:
		return fmt.Sprintf("%d d ago", int(elapsed/(24*time.Hour)))
	}
}

// priorityBars is the signal-bars icon every priority label carries. CSS fills the bars the
// label's own class names, so Low shows one, Medium two and High three.
const priorityBars = `<svg class="bars" viewBox="0 0 12 12" width="12" height="12" aria-hidden="true" focusable="false"><rect class="signal bar-1" x="0" y="6" width="2" height="6" rx="1"></rect><rect class="signal bar-2" x="5" y="3" width="2" height="9" rx="1"></rect><rect class="signal bar-3" x="10" y="0" width="2" height="12" rx="1"></rect></svg>`

// statusPill returns a status as a tinted pill carrying the status's own class, so CSS
// colours it and the name always shows beside the colour.
func statusPill(status string) template.HTML {
	key := template.HTMLEscapeString(status)
	return template.HTML(`<span class="pill status-` + key + `">` + template.HTMLEscapeString(statusName(status)) + `</span>`)
}

// priorityLabel returns a priority as the signal-bars icon and the priority word, carrying
// the priority's own class for the bars' colour.
func priorityLabel(priority string) template.HTML {
	key := template.HTMLEscapeString(priority)
	return template.HTML(`<span class="priority priority-` + key + `">` + priorityBars + `<span>` + template.HTMLEscapeString(priorityName(priority)) + `</span></span>`)
}

// statusList returns every status with its display name, in their life order.
func statusList() []named {
	statuses := make([]named, 0, len(statusOrder))
	for _, status := range statusOrder {
		statuses = append(statuses, named{Key: status, Name: statusName(status)})
	}
	return statuses
}

// initials returns up to two initials from a name, for the list's assignee avatar.
func initials(name string) string {
	letters := make([]rune, 0, 2)
	for _, word := range strings.Fields(name) {
		letters = append(letters, unicode.ToUpper([]rune(word)[0]))
		if len(letters) == 2 {
			break
		}
	}
	return string(letters)
}
