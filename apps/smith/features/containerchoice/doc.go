// Package containerchoice keeps the container engine chosen for this machine
// (docker, podman, nerdctl or a typed program) in machine.json in the smith
// home, offers the choice (smith tools engine), and hands it to every run
// through containerengine.EnvVar.
package containerchoice
