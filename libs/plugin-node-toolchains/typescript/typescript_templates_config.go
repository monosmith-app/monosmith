package typescript

import (
	"maps"

	"github.com/monosmith-app/monosmith/libs/plugin-node/scaffolding"
	"github.com/monosmith-app/monosmith/libs/plugin-node/toolchainversions"
	"github.com/monosmith-app/monosmith/libs/plugin-node/tsconfigchain"
)

// templates is the TypeScript starter the plugin scaffolds from.
var templates = scaffolding.TemplateSet{
	Slice: sliceTemplates, App: appTemplates, Lib: libTemplates, Package: packageTemplates,
	Root: tsconfigchain.NodeRoot(), DevDependencies: devDependencies, AppZones: true,
}

// devDependencies are the root TypeScript tooling a workspace pins. Nothing
// installs "latest"; bump these deliberately. TypeScript stays on 6.x until
// ts-jest and typescript-eslint support 7.
var devDependencies = map[string]string{
	"@types/node":         toolchainversions.TypesNode,
	"typescript":          toolchainversions.TypeScript,
	"@monosmith/tsconfig": "^0.1.0",
}

// GreetingSlice is the greeting slice every TypeScript project starts with:
// a contract, a use case and the slice's index (its only public door). A
// test-runner plugin (jest, vitest) adds the use case's spec.
var GreetingSlice = map[string]string{
	"[[.Dir]]/[[.Slices]]greeting/greeting.contract.ts": `/** A greeting addressed to someone. */
export interface Greeting {
  message: string
}
`,
	"[[.Dir]]/[[.Slices]]greeting/greet.use-case.ts": `import type { Greeting } from './greeting.contract.ts'

/**
 * Greets someone by name.
 * @param name - who to greet
 * @returns the greeting
 */
export function greet (name: string): Greeting {
  return { message: ` + "`Hello, ${name}!`" + ` }
}
`,
	"[[.Dir]]/[[.Slices]]greeting/index.ts": `export { greet } from './greet.use-case.ts'
export type { Greeting } from './greeting.contract.ts'
`,
}

// sliceTemplates are the greeting slice and the project's tsconfigs. The
// project's tsconfig sets rewriteRelativeImportExtensions itself: the starter
// imports './greeting/index.ts' (Node's ESM needs a file, not a directory),
// and a base smith did not write, such as a converted Nx workspace's, may not
// allow .ts specifiers.
var sliceTemplates = withGreetingSlice(map[string]string{
	"[[.Dir]]/tsconfig.json": `[[if eq .BuildConfig "tsconfig.lib.json"]]{
  "extends": "[[.Up]]tsconfig.base.json",
  "files": [],
  "include": [],
  "references": [
    { "path": "./tsconfig.lib.json" }[[if .TsconfigSpec]],
    { "path": "./tsconfig.spec.json" }[[end]]
  ]
}
[[else]]` + projectTsconfig + `[[end]]`,
	"[[.Dir]]/tsconfig.build.json": `{
  "extends": "./tsconfig.json",
  "compilerOptions": { "outDir": "[[.Build]]" },
  "exclude": ["src/**/*.[[.TestSuffix]].ts"]
}
`,
})

// projectTsconfig is the compiler configuration of a project: the content of
// tsconfig.json, or of tsconfig.lib.json when tsconfig.json only references it.
const projectTsconfig = `{
  "extends": "[[.Up]]tsconfig.base.json",
  "compilerOptions": {
    "rootDir": "src",
    "rewriteRelativeImportExtensions": true,
    "types": [[.TSTypes]][[.TSPaths]]
  },
  "include": ["src"]
}
`

// libTsconfig is the tsconfig.lib.json of a project whose siblings have one: the
// build configuration, which tsconfig.json references.
const libTsconfig = `{
  "extends": "[[.Up]]tsconfig.base.json",
  "compilerOptions": {
    "rootDir": "src",
    "outDir": "[[.Build]]",
    "rewriteRelativeImportExtensions": true,
    "types": [[.TSTypes]][[.TSPaths]]
  },
  "include": ["src"],
  "exclude": ["src/**/*.[[.TestSuffix]].ts"]
}
`

// specTsconfig is the tsconfig.spec.json of a project whose siblings have one.
const specTsconfig = `{
  "extends": "[[.Up]]tsconfig.base.json",
  "compilerOptions": {
    "rootDir": "src",
    "rewriteRelativeImportExtensions": true,
    "noEmit": true,
    "types": [[.TSTypes]][[.TSPaths]]
  },
  "include": ["src/**/*.[[.TestSuffix]].ts"]
}
`

// setFor is the template set for a shape: the starter, with the tsconfig files
// the siblings have. A project whose siblings have a tsconfig.lib.json gets it in
// place of tsconfig.build.json, and a tsconfig.spec.json when they have one.
func setFor(shape map[string]string) scaffolding.TemplateSet {
	set := templates
	build, spec := scaffolding.TsconfigSet(shape)
	if build == scaffolding.TsconfigLib {
		set.Slice = maps.Clone(templates.Slice)
		delete(set.Slice, "[[.Dir]]/"+scaffolding.TsconfigBuild)
		set.Slice["[[.Dir]]/"+scaffolding.TsconfigLib] = libTsconfig
	}
	if spec {
		set.Slice = maps.Clone(set.Slice)
		set.Slice["[[.Dir]]/"+scaffolding.TsconfigSpec] = specTsconfig
	}
	return set
}

// withGreetingSlice adds the greeting slice to a project's templates.
func withGreetingSlice(templates map[string]string) map[string]string {
	maps.Copy(templates, GreetingSlice)
	return templates
}

// shapeVars are the template variables the package.json of a project reads:
// esbuild builds with esbuild, and dist leads the entry points to the build
// folder. Every lib has a build: an app that deploys it (a function app's
// package, a container) runs the build, not the TypeScript sources.
const shapeVars = `[[- $esbuild := eq (index .Shape "build.tool") "esbuild" -]]
[[- $dist := eq (index .Shape "exports.target") "dist" -]]
[[- $map := eq (index .Shape "exports.map") "map" -]]
`

// buildRef is the build folder as package.json names it.
const buildRef = `[[if .BuildLocal]]./[[end]][[.Build]]`

// entryPoints are the fields that lead to the code: the build when the siblings
// export their build (with an exports map when they have one), else the source.
const entryPoints = `[[if $dist]]  "main": "` + buildRef + `/index.js",
  "types": "` + buildRef + `/index.d.ts",
[[if $map]]  "exports": {
    "./package.json": "./package.json",
    ".": {
      "types": "` + buildRef + `/index.d.ts",
      "import": "` + buildRef + `/index.js",
      "default": "` + buildRef + `/index.js"
    }
  },
[[end]][[if .BuildLocal]]  "files": ["dist"],
[[end]][[else]]  "exports": "./src/index.ts",
[[end]]`

// typecheckProject is what the typecheck script gives tsc: the tsconfig that has
// the compiler options. With a tsconfig.lib.json, which leaves the tests out,
// the tsconfig.spec.json is checked too, so a type error in a test fails it.
const typecheckProject = `[[if eq .BuildConfig "tsconfig.lib.json"]]tsconfig.lib.json --noEmit[[if .TsconfigSpec]] && tsc -p tsconfig.spec.json --noEmit[[end]][[else]]tsconfig.json --noEmit[[end]]`

// libraryBuild is the build script of a lib or package: tsc, or esbuild for the
// code and tsc for the declarations. The declarations use --outDir, not
// --declarationDir: with a composite or incremental base, tsc then writes its
// .tsbuildinfo into the build folder too, so smith clears both before a build.
// A .tsbuildinfo left beside the tsconfig made tsc think dist was up to date
// and write no .d.ts at all.
const libraryBuild = `[[if $esbuild]]esbuild src/index.ts --bundle --packages=external --platform=node --format=esm --outdir=[[.Build]] && tsc -p [[.BuildConfig]] --declaration --emitDeclarationOnly --outDir [[.Build]][[else]]tsc -p [[.BuildConfig]][[if $dist]] --declaration[[end]] --outDir [[.Build]][[end]]`

var appTemplates = map[string]string{
	"[[.Dir]]/package.json": shapeVars + `{
  "name": "[[.Package]]",
  "version": "0.0.0",
  "private": true,
  "type": "module",
  "smith": { "kind": "app"[[if .Stack]], "stack": "[[.Stack]]"[[end]] },
  "main": "[[.Build]]/main.js",
  "scripts": {
    "build": "[[if $esbuild]]esbuild src/main.ts --bundle --packages=external --platform=node --format=esm --outdir=[[.Build]][[else]]tsc -p [[.BuildConfig]] --outDir [[.Build]][[end]]",
    "typecheck": "tsc -p ` + typecheckProject + `",
    "start": "node --enable-source-maps [[.Build]]/main.js",
    "dev": "node --watch --inspect --conditions=source src/main.ts"
  }
}
`,
	"[[.Dir]]/src/main.ts": `import { greet } from './features/greeting/index.ts'

process.stdout.write(greet('world').message + '\n')
`,
}

var libTemplates = map[string]string{
	"[[.Dir]]/package.json": shapeVars + `{
  "name": "[[.Package]]",
  "version": "0.0.0",
  "private": true,
  "type": "module",
  "smith": { "kind": "lib"[[if .Stack]], "stack": "[[.Stack]]"[[end]] },
` + entryPoints + `  "scripts": {
    "build": "` + libraryBuild + `",
    "typecheck": "tsc -p ` + typecheckProject + `"
  }
}
`,
	"[[.Dir]]/src/index.ts": `export { greet } from './greeting/index.ts'
export type { Greeting } from './greeting/index.ts'
`,
}

var packageTemplates = map[string]string{
	"[[.Dir]]/package.json": shapeVars + `{
  "name": "[[.Package]]",
  "version": "0.0.0",
  "description": "[[.Name]]",
  "license": "MIT",
  "type": "module",
  "smith": { "kind": "package"[[if .Stack]], "stack": "[[.Stack]]"[[end]] },
` + entryPoints + `  "publishConfig": { "access": "public" },
  "scripts": {
    "build": "` + libraryBuild + `",
    "typecheck": "tsc -p ` + typecheckProject + `"
  }
}
`,
	"[[.Dir]]/src/index.ts": `export { greet } from './greeting/index.ts'
export type { Greeting } from './greeting/index.ts'
`,
	"[[.Dir]]/README.md": `# [[.Package]]

Generated by smith. Released automatically from conventional commits.
`,
}
