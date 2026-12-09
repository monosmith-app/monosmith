import { existsSync } from 'node:fs'
import { join } from 'node:path'
import { includeIgnoreFile } from '@eslint/compat'

/**
 * The workspace's `.gitignore` as ESLint ignores.
 *
 * @remarks
 * A flat config does not read `.gitignore`, so ESLint linted what git never
 * sees: a test's leftover output, a local scratch file. One such file with
 * broken JSON failed `smith lint` in a workspace whose committed files were
 * clean. Only the root `.gitignore` is read.
 *
 * @param workspaceRoot - The workspace folder, where `.gitignore` sits.
 * @returns One ignores block, or none when the workspace has no `.gitignore`.
 */
export default function gitignore (workspaceRoot) {
  const file = join(workspaceRoot, '.gitignore')

  return existsSync(file) ? [{ ...includeIgnoreFile(file), name: 'monosmith/gitignore' }] : []
}
