// Package icons provides Markpad's crisp 24x24 Lucide-style stroke SVG icons
// parsed once for MyGo native vector rendering.
package icons

import (
	"fmt"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Name identifies an icon in the registry.
type Name string

const (
	// Navigation & Window chrome
	Home          Name = "home"
	Back          Name = "back"
	Forward       Name = "forward"
	Folder        Name = "folder"
	FolderOpen    Name = "folder-open"
	FileText      Name = "file-text"
	FilePlus      Name = "file-plus"
	Window        Name = "window"
	Plus          Name = "plus"
	Close         Name = "close"
	MoreVertical  Name = "more-vertical"
	ChevronRight  Name = "chevron-right"
	ChevronDown   Name = "chevron-down"
	Pin           Name = "pin"
	PinOff        Name = "pin-off"
	Search        Name = "search"
	Settings      Name = "settings"
	Refresh       Name = "refresh"
	Save          Name = "save"
	ExportHTML    Name = "export-html"
	ExportPDF     Name = "export-pdf"
	Exit          Name = "exit"
	Sun           Name = "sun"
	Moon          Name = "moon"
	Monitor       Name = "monitor"
	Palette       Name = "palette"
	Zen           Name = "zen"
	ZenExit       Name = "zen-exit"
	LayoutSplit   Name = "layout-split"
	LayoutEdit    Name = "layout-edit"
	LayoutPreview Name = "layout-preview"
	Swap          Name = "swap"
	LinkScroll    Name = "link-scroll"
	Sidebar       Name = "sidebar"
	ListTree      Name = "list-tree"
	FullWidth     Name = "full-width"
	ZoomIn        Name = "zoom-in"
	ZoomOut       Name = "zoom-out"
	Tabs          Name = "tabs"

	// Editor formatting toolbar
	Bold          Name = "bold"
	Italic        Name = "italic"
	Underline     Name = "underline"
	Strikethrough Name = "strikethrough"
	InlineCode    Name = "inline-code"
	CodeBlock     Name = "code-block"
	Quote         Name = "quote"
	Callout       Name = "callout"
	H1            Name = "h1"
	H2            Name = "h2"
	H3            Name = "h3"
	H4            Name = "h4"
	H5            Name = "h5"
	H6            Name = "h6"
	Rule          Name = "horizontal-rule"
	Math          Name = "math"
	InlineMath    Name = "inline-math"
	Diagram       Name = "diagram"
	Highlight     Name = "highlight"
	Sub           Name = "sub"
	Sup           Name = "sup"
	Keyboard      Name = "keyboard"
	Upload        Name = "upload"
	Globe         Name = "globe"
	BulletList    Name = "bullet-list"
	OrderedList   Name = "ordered-list"
	Checklist     Name = "checklist"
	Link          Name = "link"
	Image         Name = "image"
	Table         Name = "table"
	EyeOff        Name = "eye-off"

	// Callouts & Actions
	Info         Name = "info"
	Tip          Name = "tip"
	Important    Name = "important"
	Warning      Name = "warning"
	Caution      Name = "caution"
	Check        Name = "check"
	Copy         Name = "copy"
	Trash        Name = "trash"
	ExternalLink Name = "external-link"
	Undo         Name = "undo"
	Redo         Name = "redo"
	Tag          Name = "tag"
	Merge        Name = "merge"
	Sparkles     Name = "sparkles"
)

const svgOpen = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">`
const svgClose = `</svg>`

var rawIcons = map[Name]string{
	Home:          svgOpen + `<path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><polyline points="9 22 9 12 15 12 15 22"/>` + svgClose,
	Back:          svgOpen + `<polyline points="15 18 9 12 15 6"/>` + svgClose,
	Forward:       svgOpen + `<polyline points="9 18 15 12 9 6"/>` + svgClose,
	Folder:        svgOpen + `<path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>` + svgClose,
	FolderOpen:    svgOpen + `<path d="m6 14 1.5-2.9A2 2 0 0 1 9.24 10H20a2 2 0 0 1 1.94 2.5l-1.54 6a2 2 0 0 1-1.95 1.5H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h3.9a2 2 0 0 1 1.69.9l.81 1.2a2 2 0 0 0 1.67.9H18a2 2 0 0 1 2 2v2"/>` + svgClose,
	FileText:      svgOpen + `<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/><line x1="10" y1="9" x2="8" y2="9"/>` + svgClose,
	FilePlus:      svgOpen + `<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="12" y1="18" x2="12" y2="12"/><line x1="9" y1="15" x2="15" y2="15"/>` + svgClose,
	Window:        svgOpen + `<rect x="3" y="4" width="18" height="16" rx="2"/><line x1="3" y1="9" x2="21" y2="9"/>` + svgClose,
	Plus:          svgOpen + `<line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/>` + svgClose,
	Close:         svgOpen + `<line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/>` + svgClose,
	MoreVertical:  svgOpen + `<circle cx="12" cy="12" r="1"/><circle cx="12" cy="5" r="1"/><circle cx="12" cy="19" r="1"/>` + svgClose,
	ChevronRight:  svgOpen + `<polyline points="9 18 15 12 9 6"/>` + svgClose,
	ChevronDown:   svgOpen + `<polyline points="6 9 12 15 18 9"/>` + svgClose,
	Pin:           svgOpen + `<line x1="12" y1="17" x2="12" y2="22"/><path d="M5 17h14v-1.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V6h1a2 2 0 0 0 0-4H8a2 2 0 0 0 0 4h1v4.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24Z"/>` + svgClose,
	PinOff:        svgOpen + `<line x1="2" y1="2" x2="22" y2="22"/><line x1="12" y1="17" x2="12" y2="22"/><path d="M9 9v1.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V17h12"/><path d="M15 9.34V6h1a2 2 0 0 0 0-4H7.89"/>` + svgClose,
	Search:        svgOpen + `<circle cx="11" cy="11" r="7"/><line x1="21" y1="21" x2="16.65" y2="16.65"/>` + svgClose,
	Settings:      svgOpen + `<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"/>` + svgClose,
	Refresh:       svgOpen + `<polyline points="23 4 23 10 17 10"/><path d="M20.49 15A9 9 0 1 1 18 5.64L23 10"/>` + svgClose,
	Save:          svgOpen + `<path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z"/><polyline points="17 21 17 13 7 13 7 21"/><polyline points="7 3 7 8 15 8"/>` + svgClose,
	ExportHTML:    svgOpen + `<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><polyline points="10 13 8 15 10 17"/><polyline points="14 13 16 15 14 17"/>` + svgClose,
	ExportPDF:     svgOpen + `<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="9" y1="15" x2="15" y2="15"/>` + svgClose,
	Exit:          svgOpen + `<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" y1="12" x2="9" y2="12"/>` + svgClose,
	Sun:           svgOpen + `<circle cx="12" cy="12" r="5"/><line x1="12" y1="1" x2="12" y2="3"/><line x1="12" y1="21" x2="12" y2="23"/><line x1="4.22" y1="4.22" x2="5.64" y2="5.64"/><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"/><line x1="1" y1="12" x2="3" y2="12"/><line x1="21" y1="12" x2="23" y2="12"/><line x1="4.22" y1="19.78" x2="5.64" y2="18.36"/><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"/>` + svgClose,
	Moon:          svgOpen + `<path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/>` + svgClose,
	Monitor:       svgOpen + `<rect x="2" y="3" width="20" height="14" rx="2" ry="2"/><line x1="8" y1="21" x2="16" y2="21"/><line x1="12" y1="17" x2="12" y2="21"/>` + svgClose,
	Palette:       svgOpen + `<circle cx="13.5" cy="6.5" r=".5"/><circle cx="17.5" cy="10.5" r=".5"/><circle cx="8.5" cy="7.5" r=".5"/><circle cx="6.5" cy="12.5" r=".5"/><path d="M12 2C6.5 2 2 6.5 2 12s4.5 10 10 10c.926 0 1.648-.746 1.648-1.688 0-.437-.18-.835-.437-1.125-.29-.289-.438-.652-.438-1.125a1.64 1.64 0 0 1 1.668-1.668h1.996c3.051 0 5.555-2.503 5.555-5.554C21.965 6.012 17.461 2 12 2z"/>` + svgClose,
	Zen:           svgOpen + `<circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="3"/>` + svgClose,
	ZenExit:       svgOpen + `<path d="M8 3v3a2 2 0 0 1-2 2H3"/><path d="M21 8h-3a2 2 0 0 1-2-2V3"/><path d="M3 16h3a2 2 0 0 1 2 2v3"/><path d="M16 21v-3a2 2 0 0 1 2-2h3"/>` + svgClose,
	LayoutSplit:   svgOpen + `<rect x="3" y="3" width="18" height="18" rx="2"/><line x1="12" y1="3" x2="12" y2="21"/>` + svgClose,
	LayoutEdit:    svgOpen + `<path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/>` + svgClose,
	LayoutPreview: svgOpen + `<path d="M2 12s3-7 10-7 10 7 10 7-3 7-10 7-10-7-10-7Z"/><circle cx="12" cy="12" r="3"/>` + svgClose,
	Swap:          svgOpen + `<polyline points="17 1 21 5 17 9"/><path d="M3 11V9a4 4 0 0 1 4-4h14"/><polyline points="7 23 3 19 7 15"/><path d="M21 13v2a4 4 0 0 1-4 4H3"/>` + svgClose,
	LinkScroll:    svgOpen + `<path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/>` + svgClose,
	Sidebar:       svgOpen + `<rect x="3" y="3" width="18" height="18" rx="2"/><line x1="9" y1="3" x2="9" y2="21"/>` + svgClose,
	ListTree:      svgOpen + `<path d="M21 12h-8"/><path d="M21 6H8"/><path d="M21 18h-8"/><path d="M3 6v4c0 1.1.9 2 2 2h3"/><path d="M3 10v6c0 1.1.9 2 2 2h3"/>` + svgClose,
	FullWidth:     svgOpen + `<polyline points="15 3 21 3 21 9"/><polyline points="9 21 3 21 3 15"/><line x1="21" y1="3" x2="14" y2="10"/><line x1="3" y1="21" x2="10" y2="14"/>` + svgClose,
	ZoomIn:        svgOpen + `<circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/><line x1="11" y1="8" x2="11" y2="14"/><line x1="8" y1="11" x2="14" y2="11"/>` + svgClose,
	ZoomOut:       svgOpen + `<circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/><line x1="8" y1="11" x2="14" y2="11"/>` + svgClose,
	Tabs:          svgOpen + `<rect x="3" y="3" width="18" height="18" rx="2"/><line x1="3" y1="9" x2="21" y2="9"/><line x1="9" y1="21" x2="9" y2="9"/>` + svgClose,

	Bold:          svgOpen + `<path d="M6 4h8a4 4 0 0 1 4 4 4 4 0 0 1-4 4H6z"/><path d="M6 12h9a4 4 0 0 1 4 4 4 4 0 0 1-4 4H6z"/>` + svgClose,
	Italic:        svgOpen + `<line x1="19" y1="4" x2="10" y2="4"/><line x1="14" y1="20" x2="5" y2="20"/><line x1="15" y1="4" x2="9" y2="20"/>` + svgClose,
	Underline:     svgOpen + `<path d="M6 3v7a6 6 0 0 0 6 6 6 6 0 0 0 6-6V3"/><line x1="4" y1="21" x2="20" y2="21"/>` + svgClose,
	Strikethrough: svgOpen + `<path d="M16 4H9a3 3 0 0 0-2.83 4"/><path d="M14 12a4 4 0 0 1 0 8H6"/><line x1="4" y1="12" x2="20" y2="12"/>` + svgClose,
	InlineCode:    svgOpen + `<polyline points="16 18 22 12 16 6"/><polyline points="8 6 2 12 8 18"/>` + svgClose,
	CodeBlock:     svgOpen + `<rect x="3" y="4" width="18" height="16" rx="2"/><polyline points="9 10 7 12 9 14"/><polyline points="15 10 17 12 15 14"/><line x1="13" y1="9" x2="11" y2="15"/>` + svgClose,
	Quote:         svgOpen + `<path d="M3 21c3 0 7-1 7-8V5c0-1.25-.756-2.017-2-2H4c-1.25 0-2 .75-2 1.972V11c0 1.25.75 2 2 2 1 0 1 0 1 1v1c0 1-1 2-2 2s-1 .008-1 1.031V20c0 1 0 1 1 1z"/><path d="M15 21c3 0 7-1 7-8V5c0-1.25-.757-2.017-2-2h-4c-1.25 0-2 .75-2 1.972V11c0 1.25.75 2 2 2h.75c0 2.25.25 4-2.75 4v3c0 1 0 1 1 1z"/>` + svgClose,
	Callout:       svgOpen + `<path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/><line x1="12" y1="8" x2="12" y2="11"/><line x1="12" y1="14" x2="12.01" y2="14"/>` + svgClose,
	H1:            svgOpen + `<path d="M4 12h8"/><path d="M4 18V6"/><path d="M12 18V6"/><path d="m17 12 3-2v8"/>` + svgClose,
	H2:            svgOpen + `<path d="M4 12h8"/><path d="M4 18V6"/><path d="M12 18V6"/><path d="M21 18h-4c0-4 4-3 4-6 0-1.5-2-2.5-4-1"/>` + svgClose,
	H3:            svgOpen + `<path d="M4 12h8"/><path d="M4 18V6"/><path d="M12 18V6"/><path d="M17.5 10.5c1.7-1 3.5 0 3.5 1.5a2 2 0 0 1-2 2"/><path d="M17 17.5c2 1.5 4 .3 4-1.5a2 2 0 0 0-2-2"/>` + svgClose,
	H4:            svgOpen + `<path d="M4 12h8"/><path d="M4 18V6"/><path d="M12 18V6"/><path d="M17 10v4h4"/><path d="M21 10v8"/>` + svgClose,
	H5:            svgOpen + `<path d="M4 12h8"/><path d="M4 18V6"/><path d="M12 18V6"/><path d="M17 13v-3h4"/><path d="M17 17.7c.4.2.8.3 1.3.3 1.5 0 2.7-1.1 2.7-2.5S19.8 13 18.3 13H17"/>` + svgClose,
	H6:            svgOpen + `<path d="M4 12h8"/><path d="M4 18V6"/><path d="M12 18V6"/><circle cx="19" cy="16" r="2"/><path d="M20 10c-2 2-3 3.5-3 6"/>` + svgClose,
	Rule:          svgOpen + `<line x1="3" y1="12" x2="21" y2="12"/><circle cx="5" cy="7" r="1"/><circle cx="12" cy="7" r="1"/><circle cx="19" cy="7" r="1"/>` + svgClose,
	Math:          svgOpen + `<path d="M18 7V4H6l6 8-6 8h12v-3"/>` + svgClose,
	InlineMath:    svgOpen + `<line x1="12" y1="2" x2="12" y2="22"/><path d="M17 5H9.5a3.5 3.5 0 0 0 0 7h5a3.5 3.5 0 0 1 0 7H6"/>` + svgClose,
	Diagram:       svgOpen + `<rect x="3" y="3" width="6" height="6" rx="1"/><rect x="15" y="15" width="6" height="6" rx="1"/><path d="M9 6h4a2 2 0 0 1 2 2v7"/>` + svgClose,
	Highlight:     svgOpen + `<path d="m9 11-6 6v3h9l3-3"/><path d="m22 12-4.6 4.6a2 2 0 0 1-2.8 0l-5.2-5.2a2 2 0 0 1 0-2.8L14 4"/>` + svgClose,
	Sub:           svgOpen + `<path d="m4 5 8 8"/><path d="m12 5-8 8"/><path d="M20 19h-4c0-1.5.44-2 1.5-2.5S20 15.33 20 14c0-.47-.17-.93-.48-1.29a2.11 2.11 0 0 0-2.62-.44c-.42.24-.74.62-.9 1.07"/>` + svgClose,
	Sup:           svgOpen + `<path d="m4 19 8-8"/><path d="m12 19-8-8"/><path d="M20 12h-4c0-1.5.442-2 1.5-2.5S20 8.334 20 7.002c0-.472-.17-.93-.484-1.29a2.105 2.105 0 0 0-2.617-.436c-.42.239-.738.614-.899 1.06"/>` + svgClose,
	Keyboard:      svgOpen + `<rect x="2" y="4" width="20" height="16" rx="2"/><path d="M6 8h.01"/><path d="M10 8h.01"/><path d="M14 8h.01"/><path d="M18 8h.01"/><path d="M8 12h.01"/><path d="M12 12h.01"/><path d="M16 12h.01"/><path d="M7 16h10"/>` + svgClose,
	Upload:        svgOpen + `<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/>` + svgClose,
	Globe:         svgOpen + `<circle cx="12" cy="12" r="10"/><line x1="2" y1="12" x2="22" y2="12"/><path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"/>` + svgClose,
	BulletList:    svgOpen + `<line x1="8" y1="6" x2="21" y2="6"/><line x1="8" y1="12" x2="21" y2="12"/><line x1="8" y1="18" x2="21" y2="18"/><line x1="3" y1="6" x2="3.01" y2="6"/><line x1="3" y1="12" x2="3.01" y2="12"/><line x1="3" y1="18" x2="3.01" y2="18"/>` + svgClose,
	OrderedList:   svgOpen + `<line x1="10" y1="6" x2="21" y2="6"/><line x1="10" y1="12" x2="21" y2="12"/><line x1="10" y1="18" x2="21" y2="18"/><path d="M4 6h1v4"/><path d="M4 10h2"/><path d="M6 18H4c0-1 2-2 2-3s-1-1.5-2-1"/>` + svgClose,
	Checklist:     svgOpen + `<rect x="3" y="5" width="6" height="6" rx="1"/><path d="m3 17 2 2 4-4"/><path d="M13 6h8"/><path d="M13 12h8"/><path d="M13 18h8"/>` + svgClose,
	Link:          svgOpen + `<path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/>` + svgClose,
	Image:         svgOpen + `<rect x="3" y="3" width="18" height="18" rx="2" ry="2"/><circle cx="8.5" cy="8.5" r="1.5"/><polyline points="21 15 16 10 5 21"/>` + svgClose,
	Table:         svgOpen + `<rect x="3" y="3" width="18" height="18" rx="2"/><line x1="3" y1="9" x2="21" y2="9"/><line x1="3" y1="15" x2="21" y2="15"/><line x1="12" y1="3" x2="12" y2="21"/>` + svgClose,
	EyeOff:        svgOpen + `<path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94"/><path d="M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19"/><line x1="1" y1="1" x2="23" y2="23"/>` + svgClose,

	Info:         svgOpen + `<circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/>` + svgClose,
	Tip:          svgOpen + `<path d="M9 18h6"/><path d="M10 22h4"/><path d="M12 2a7 7 0 0 0-4 12.7V17h8v-2.3A7 7 0 0 0 12 2z"/>` + svgClose,
	Important:    svgOpen + `<rect x="3" y="3" width="18" height="18" rx="2"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/>` + svgClose,
	Warning:      svgOpen + `<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/>` + svgClose,
	Caution:      svgOpen + `<polygon points="7.86 2 16.14 2 22 7.86 22 16.14 16.14 22 7.86 22 2 16.14 2 7.86 7.86 2"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/>` + svgClose,
	Check:        svgOpen + `<polyline points="20 6 9 17 4 12"/>` + svgClose,
	Copy:         svgOpen + `<rect x="9" y="9" width="13" height="13" rx="2" ry="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>` + svgClose,
	Trash:        svgOpen + `<polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/>` + svgClose,
	ExternalLink: svgOpen + `<path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/>` + svgClose,
	Undo:         svgOpen + `<path d="M3 7v6h6"/><path d="M21 17a9 9 0 0 0-9-9 9 9 0 0 0-6 2.3L3 13"/>` + svgClose,
	Redo:         svgOpen + `<path d="M21 7v6h-6"/><path d="M3 17a9 9 0 0 1 9-9 9 9 0 0 1 6 2.3l3 2.7"/>` + svgClose,
	Tag:          svgOpen + `<path d="M12 2H2v10l9.29 9.29c.94.94 2.48.94 3.42 0l6.58-6.58c.94-.94.94-2.48 0-3.42L12 2Z"/><path d="M7 7h.01"/>` + svgClose,
	Merge:        svgOpen + `<circle cx="18" cy="18" r="3"/><circle cx="6" cy="6" r="3"/><path d="M6 21V9a9 9 0 0 0 9 9"/>` + svgClose,
	Sparkles:     svgOpen + `<path d="m12 3-1.912 5.813a2 2 0 0 1-1.275 1.275L3 12l5.813 1.912a2 2 0 0 1 1.275 1.275L12 21l1.912-5.813a2 2 0 0 1 1.275-1.275L21 12l-5.813-1.912a2 2 0 0 1-1.275-1.275L12 3Z"/>` + svgClose,
}

var (
	cacheMu sync.RWMutex
	parsed  = map[Name]*ui.SVG{}
)

// All returns every registered icon name.
func All() []Name {
	out := make([]Name, 0, len(rawIcons))
	for k := range rawIcons {
		out = append(out, k)
	}
	return out
}

// Get returns the parsed *ui.SVG for name, caching it after first parse.
func Get(name Name) (*ui.SVG, error) {
	cacheMu.RLock()
	if ic, ok := parsed[name]; ok {
		cacheMu.RUnlock()
		return ic, nil
	}
	cacheMu.RUnlock()

	raw, ok := rawIcons[name]
	if !ok {
		return nil, fmt.Errorf("unknown icon %q", name)
	}
	ic, err := ui.ParseSVG([]byte(raw))
	if err != nil {
		return nil, fmt.Errorf("parse icon %q: %w", name, err)
	}
	cacheMu.Lock()
	parsed[name] = ic
	cacheMu.Unlock()
	return ic, nil
}

// View renders an icon tinted to color at size DIPs.
func View(name Name, size float32, color s.Color) ui.Element {
	ic, err := Get(name)
	if err != nil {
		return ui.Text("?").Style(s.FontSize(size), s.TextColor(color))
	}
	return ui.Icon(ic).Style(s.Width(size), s.Height(size), s.TextColor(color))
}

// ViewMuted renders an icon using the theme's muted text color.
func ViewMuted(name Name, size float32) ui.Element {
	return View(name, size, s.Palette.TextMuted)
}

// ViewText renders an icon using the theme's primary text color.
func ViewText(name Name, size float32) ui.Element {
	return View(name, size, s.Palette.Text)
}
