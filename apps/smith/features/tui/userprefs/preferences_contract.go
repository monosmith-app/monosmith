package userprefs

import "time"

// Preferences are what one person chose for the interface.
type Preferences struct {
	// Theme is dark, light or plain; "" (or auto) lets the terminal decide.
	Theme string `json:"theme,omitempty"`
	// Icons is unicode or ascii; "" (or auto) lets the terminal decide.
	Icons string `json:"icons,omitempty"`
	// SettingsTipSeen is true once the Settings tab was opened, so Home stops
	// pointing at it.
	SettingsTipSeen bool `json:"settingsTipSeen,omitempty"`
	// Splits are the sizes the person gave the panels by moving the dividers
	// between them, in cells, by divider (for example "doctor.detail").
	Splits map[string]int `json:"splits,omitempty"`
	// CommitChoices are the answers to "commit each change so it can be
	// undone?" that are kept for the person only, by workspace root: "no" or
	// "ask". A "yes" is written in smith.toml, where smith reads it.
	CommitChoices map[string]string `json:"commitChoices,omitempty"`
	// Pins are the projects the person pinned to the rail, by workspace root, in
	// the order they were pinned. They are the person's own: they never go into
	// smith.toml or any file of the workspace.
	Pins map[string][]string `json:"pins,omitempty"`
	// CompletionOffer is what the person answered to "Set up tab completion?":
	// "no" (never ask again), "later" (ask again after CompletionAskAfter) or
	// "installed" (smith wrote the completion script). "" means not asked yet.
	CompletionOffer string `json:"completionOffer,omitempty"`
	// CompletionAskAfter is when to ask again after the answer "later".
	CompletionAskAfter time.Time `json:"completionAskAfter,omitzero"`
	// StartInDock is true once the person chose to always run start tasks in
	// the terminal dock, so the interface stops asking first.
	StartInDock bool `json:"startInDock,omitempty"`
}

// FileName is the file in the smith home.
const FileName = "tui.json"
