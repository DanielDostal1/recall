# Working on Recall

Start with the [README](README.md) for setup and the [code tour](docs/RUNNING.md#code-tour) for the project layout.

## Development

- Run `make run` to build the Vue UI and start the Go server. For live UI changes, run `npm --prefix web run dev`
  in a second terminal with the server on port 8080.
- Edit the UI in `web/src/`. Keep the request and response types in `web/src/types.ts` in sync with the Go API.
- Format changed Go files with `gofmt`. Run `make check` before submitting changes. Use temporary vaults and the
  fake tutor in `workflow_test.go` for tests so they work without a Codex login.
- Hard-wrap Markdown at 120 characters. Update the README or [run guide](docs/RUNNING.md) when behavior changes.
- Before authoring a lesson, read [the activity contract](docs/ACTIVITIES.md) and
  [registry](web/src/activities/registry.json). Omit `activity` unless the exact model teaches the objective.
  Check all sources, solve each quiz independently and give a worked `check` for the teach-back when possible.

## Protect learner data

- Use `starter/` for public examples. Never commit a personal vault, study history, imported documents or credentials.
- Keep the server on loopback. Treat imported material and tutor replies as untrusted input. Only Go writes the vault.
- Preserve lesson IDs and exercise order when updating existing paths. Saved attempts refer to them.
- Save explanations before requesting feedback. A retry must reuse the pending attempt, even after a restart.
