package main

const (
	widgetType    = "text-with-buttons"
	widgetRefresh = "30s"
)

// WidgetButton is one Umbrel text-with-buttons action. Buttons only open links.
type WidgetButton struct {
	Text string `json:"text"`
	Icon string `json:"icon,omitempty"`
	Link string `json:"link"`
}

// WidgetPayload matches the Umbrel text-with-buttons JSON shape.
type WidgetPayload struct {
	Type    string         `json:"type"`
	Refresh string         `json:"refresh"`
	Title   string         `json:"title"`
	Text    string         `json:"text"`
	Subtext string         `json:"subtext,omitempty"`
	Link    string         `json:"link,omitempty"`
	Buttons []WidgetButton `json:"buttons"`
}

func pinnedWidget(note Note) WidgetPayload {
	return WidgetPayload{
		Type:    widgetType,
		Refresh: widgetRefresh,
		Title:   widgetTitle(note.Title),
		Text:    previewLine(note.Body),
		Subtext: "Pinned note",
		Link:    "/edit",
		Buttons: []WidgetButton{
			{Text: "Edit", Icon: "pencil", Link: "/edit"},
			{Text: "New", Icon: "plus", Link: "/new"},
		},
	}
}

func unpinnedWidget() WidgetPayload {
	return WidgetPayload{
		Type:    widgetType,
		Refresh: widgetRefresh,
		Title:   "Widget Notes",
		Text:    "No note pinned",
		Link:    "/new",
		Buttons: []WidgetButton{
			{Text: "New", Icon: "plus", Link: "/new"},
		},
	}
}
