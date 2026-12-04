// Package defaultconfig moves a Node package to smith's default config, the one
// `smith add package <name> --lang node --fresh` writes: one tsconfig.json and
// a tsconfig.build.json, a tsc build into the package's dist, the Jest settings
// in package.json (ts-jest), exports that name the source, and relative imports
// that name their .ts file. A converted package (Nx) and a new one then share
// one config, so a fix of the default reaches both.
//
// The doctor checks say what differs; the fixes write the default and keep what
// belongs to the package: the extra steps of its build (a bin bundle), its Jest
// setup files, and the options of the workspace's tsconfig base that do not
// fight the default build. A package with something the move cannot carry (an
// exports subpath, a Jest option it does not know) is reported with the reason,
// and no fix is offered.
package defaultconfig
