package project

type WindowField struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Value    any    `json:"value"`
	Present  bool   `json:"present"`
	Editable bool   `json:"editable"`
}

type WindowInfo struct {
	Name       string        `json:"name"`
	Title      string        `json:"title"`
	Width      int           `json:"width"`
	Height     int           `json:"height"`
	MinWidth   int           `json:"minWidth"`
	MinHeight  int           `json:"minHeight"`
	Frameless  bool          `json:"frameless"`
	URL        string        `json:"url"`
	Background string        `json:"background"`
	File       string        `json:"file"`
	Offset     int           `json:"offset"`
	Line       int           `json:"line"`
	Fields     []WindowField `json:"fields"`
}

type ServiceMethod struct {
	Name string `json:"name"`
}

type ServiceInfo struct {
	Name    string          `json:"name"`
	Type    string          `json:"type"`
	Methods []ServiceMethod `json:"methods"`
}

type BindingParam struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type BindingMethod struct {
	Name       string         `json:"name"`
	Params     []BindingParam `json:"params"`
	ImportPath string         `json:"importPath"`
	Call       string         `json:"call"`
}

type BindingInfo struct {
	Service    string          `json:"service"`
	ImportPath string          `json:"importPath"`
	Methods    []BindingMethod `json:"methods"`
}

type TargetInfo struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Available   bool   `json:"available"`
	Entry       string `json:"entry"`
	MobileEntry string `json:"mobileEntry,omitempty"`
	Note        string `json:"note,omitempty"`
}

type ScreenInfo struct {
	Path  string `json:"path"`
	Label string `json:"label"`
}

type StylesheetInfo struct {
	File string `json:"file"`
	Name string `json:"name"`
}

type CssVarInfo struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	File  string `json:"file"`
}

type ProjectInfo struct {
	Path             string           `json:"path"`
	Name             string           `json:"name"`
	Description      string           `json:"description"`
	Module           string           `json:"module"`
	WailsVersion     string           `json:"wailsVersion"`
	Stack            string           `json:"stack"`
	Language         string           `json:"language"`
	FrontendDir      string           `json:"frontendDir"`
	ViteConfig       string           `json:"viteConfig"`
	PackageManager   string           `json:"packageManager"`
	Targets          []TargetInfo     `json:"targets"`
	Windows          []WindowInfo     `json:"windows"`
	Services         []ServiceInfo    `json:"services"`
	Bindings         []BindingInfo    `json:"bindings"`
	Screens          []ScreenInfo     `json:"screens"`
	RouterMode       string           `json:"routerMode"`
	Stylesheets      []StylesheetInfo `json:"stylesheets"`
	CssVars          []CssVarInfo     `json:"cssVars"`
	MenuFound        bool             `json:"menuFound"`
	TrayFound        bool             `json:"trayFound"`
	HasTailwind      bool             `json:"hasTailwind"`
	HasImperativeDOM bool             `json:"hasImperativeDom"`
	EntryFiles       []string         `json:"entryFiles"`
	GoFiles          []string         `json:"goFiles"`
	Warnings         []string         `json:"warnings"`
}
