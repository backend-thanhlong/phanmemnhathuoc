# ESLint config design

Date: 2026-07-06

## Scope

Configure ESLint for `apps/web` so the lint command runs non-interactively.

## Approach

Use ESLint flat config because the project has ESLint 9. Reuse Next's existing shareable configs through `FlatCompat`:

- `next/core-web-vitals`
- `next/typescript`

Keep rules at Next defaults. Do not introduce custom style rules in this change.

## Files

- Add `apps/web/eslint.config.mjs`.
- Update `apps/web/package.json` script `lint` from `next lint` to `eslint .`.

## Verification

Run `npm.cmd run lint` from `apps/web`. If lint reports existing code issues, fix only straightforward issues needed to make the configured lint command pass.
