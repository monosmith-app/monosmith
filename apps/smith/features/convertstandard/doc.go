// Package convertstandard is the last step of a full conversion that chose
// smith's configuration (smith convert --config smith): it reads each Node
// project's files to find its stack, records the stack, and brings the
// projects' configuration and the workspace's base to smith's standard, each
// replaced file kept as <file>.pre-smith. A converted project then works as
// one smith add made.
package convertstandard
