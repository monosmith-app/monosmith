// Package selfupdate is smith update: it asks the registry for the newest smith
// on the person's channel, shows what runs (the command that matches how smith
// was installed) and runs it. The command is the choice, so it does not ask;
// --check only shows the new version and changes nothing.
package selfupdate
