package screen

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

// statusNames returns every status with its display name, in their life order.
func statusList() []named {
	statuses := make([]named, 0, len(statusOrder))
	for _, status := range statusOrder {
		statuses = append(statuses, named{Key: status, Name: statusName(status)})
	}
	return statuses
}
