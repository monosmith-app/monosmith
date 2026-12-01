// Package containerengine picks the program smith runs for container images:
// docker, podman, nerdctl, or another the person names. smith and its plugins
// pick it the same way, so a build, a push and the doctor check use one engine.
package containerengine
