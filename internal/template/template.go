// Package template provides document starter templates for Phase 3.
package template

// Template is a named Markdown starter.
type Template struct {
	ID          string
	Name        string
	Description string
	Body        string
}

// All returns built-in templates.
func All() []Template {
	return []Template{
		{
			ID: "blank", Name: "Blank", Description: "Empty document",
			Body: "",
		},
		{
			ID: "note", Name: "Note", Description: "Simple note with title",
			Body: "# Note title\n\nWritten on {{date}}.\n\n## Summary\n\n- \n\n## Details\n\n",
		},
		{
			ID: "meeting", Name: "Meeting notes", Description: "Agenda and actions",
			Body: "# Meeting — {{date}}\n\n**Attendees:** \n\n## Agenda\n\n1. \n\n## Notes\n\n## Action items\n\n- [ ] \n",
		},
		{
			ID: "spec", Name: "Tech spec", Description: "Problem, proposal, plan",
			Body: "# Spec: \n\n## Problem\n\n## Proposal\n\n## Alternatives\n\n## Plan\n\n```mermaid\nflowchart LR\n  A[Research] --> B[Design]\n  B --> C[Build]\n```\n\n## Open questions\n\n",
		},
		{
			ID: "math", Name: "Math notes", Description: "LaTeX-ready notes",
			Body: "# Math notes\n\nInline: $E = mc^2$\n\nDisplay:\n\n$$\n\\sum_{i=1}^{n} i = \\frac{n(n+1)}{2}\n$$\n\n## Derivation\n\n",
		},
		{
			ID: "journal", Name: "Daily journal", Description: "Gratitude and focus",
			Body: "# {{date}}\n\n## Focus\n\n- [ ] \n\n## Notes\n\n## Gratitude\n\n1. \n",
		},
	}
}

// ByID returns a template or nil.
func ByID(id string) *Template {
	for _, t := range All() {
		if t.ID == id {
			tt := t
			return &tt
		}
	}
	return nil
}
