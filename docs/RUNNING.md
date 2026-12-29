# Run Recall

For prerequisites and a first session, see the [quick start](../README.md#quick-start).
Run `make build` to build the executable without starting it. If you don't have Make, run these commands from
the repository root:

```sh
npm --prefix web ci
npm --prefix web run build
go build -o recall .
```

The executable includes the browser UI, course library, maps, activities and starter materials. Choose one of these
commands to start the server:

```sh
./recall                         # Start or resume ./vault with starter lessons on first use
./recall ~/learning              # Open another directory or start one with tutors and no examples
./recall -port 8090 ~/learning   # Change the local port
```

Open the address printed in the terminal. Stop the server with Ctrl+C.

- AI actions use the installed `codex` command. Run `codex login status` to check the login. Use a recent CLI with
  `exec --ephemeral --ignore-user-config`. Reading, editing, local practice and review dates work without it.
- Install Poppler's `pdftotext` for PDF imports. A scan needs a text layer. Text, Markdown, PDF and public HTTP(S)
  page imports support up to 16 MiB. Web imports extract the page text without running JavaScript.

## Start without AI

Open [Course library](http://127.0.0.1:8080/#/courses) on the default port. Select any original edition to browse
its syllabus. **Add course** writes one new path to the open vault. The bundled copy stays inside the executable.
Updating Recall never replaces an enrolled path. An installed edition opens at the first lesson you have yet to
practice. Any completed practice attempt marks a lesson as practiced; the mark says nothing about mastery.

On **Read**, follow a worked example. Switch to **Activity** where available, then **Teach back**. **Self-check**
saves your explanation and reveals the worked solution. Rate it to set a review date. You can close the browser
between saving and rating. Return to that lesson’s **Teach back** tab to see your pending answer.

![Self-check in the Czech geology course, before the learner chooses a rating](images/self-check.webp)

Activity states and game scores reset when you leave. Reading, previewing a syllabus and manipulating a model
leave practice history unchanged. See [courses and languages](COURSES.md) and the [activity guide](ACTIVITIES.md).

## Try a complete session

This walkthrough uses the optional [AI tutor](../README.md#optional-ai-tutor).

1. In **Study**, choose **View source**. Read the notes or ask the current tutor a question. Close the reading pane
   and try the example from memory. **Self-check** saves your explanation, then shows the model answer so you
   can rate your reasoning and schedule a review offline. **Ask tutor** requests individual feedback instead.
   Ctrl+Enter or Cmd+Enter uses the primary action: self-check when available, tutor feedback otherwise.
2. Try interrupting the tutor after **Saved** appears. Reopen the same vault and select **Retry feedback**. The
   answer is already on disk. With a model answer you can also finish the rating locally, or use **Ask tutor
   instead**. Once feedback arrives, **Ask a follow-up** saves a new question for the next visit.
3. Use **Flashcards** to recall before revealing, or **Quiz** to apply the idea. **Generate exercises** appends
   cards and questions. **Review queue** separates due items from upcoming ones. **History** shows each attempt.
4. Add a document in **Sources**, or use **Find** to search the web and choose a result to import. Press **+** beside
   **Learning paths**, pick sources and give the tutor a goal. Request a draft or add lessons yourself. You can revise
   a draft, reorder lessons and edit their reading, question and tags. Only **Save path** writes the plan.
5. Click the path name above a lesson to edit the plan. Switch teaching style through the tutor beside the exercise,
   or create your own under **Tutors**. Ctrl+K or Cmd+K searches paths, lessons, tags, sources and tutors.
6. In **Knowledge map**, explore related work or start a prior-knowledge interview. Claims, evidence and gaps are
   separate. You can ask for an explanation or continue and return to the saved gap later. Enable **Show nearby ideas**
   to see [related lessons across subjects](COURSES.md#connect-two-subjects). Select a studied topic and use
   **Suggest new topics** to go beyond the existing paths. **Plan this topic** carries over the course language.
   Viewing a suggestion makes no change to study history or review dates.

![Practice history with a Czech explanation, its worked answer and the learner’s rating](images/history.webp)

## Vault

The directory is the database. Copy it to another machine to resume. Use one running instance per vault. Refresh the
page after manual edits. Keep filenames and IDs stable; use letters, digits, hyphens and underscores for file stems.

| File | Contents |
| --- | --- |
| `paths/<id>.json` | Goal, language, source IDs, lessons, optional activities, model answers, cards and quizzes |
| `sources/<id>.md` | Notes, imported text, web reference or extracted PDF pages |
| `sources/<id>.pdf` | Original imported PDF |
| `tutors/<id>.md` | First heading is the name; body describes the teaching style |
| `lesson.json` | Selected tutor, attempts, dates, source discussions and interview turns |

Review items use a stable lesson ID, mode and zero-based exercise index. Add new cards and questions at the end.
Lesson order can change freely. A saved answer without feedback is pending. A follow-up with no answer is waiting
for the learner. The latest completed rating sets the interval for that item. **Again** schedules ten minutes;
other ratings start at one or four days, then increase on recall up to 180 days.

**Course language** is a per-path choice. Set it before asking for a draft. It follows the path into exercises,
hints, feedback, source discussions and follow-ups. **Match my prompt** keeps automatic language choice.
**Other language…** accepts a two- or three-letter lowercase language code and an optional uppercase region,
such as `cs`, `sk` or `pt-BR`. A change affects future tutor output and the built-in activity language. Existing
notes and exercises stay intact. For a translated copy of a library course, choose **Translate draft** in its
syllabus. The translated copy gets independent lesson IDs, attempts and review dates.

The server listens on loopback. AI actions send the selected material, profile, task and learning context through
Codex. Long inputs use excerpts (the first 90,000 characters split between attached sources). For a specific section
of a large book, import the relevant pages or add an excerpt as a note. Web search sends just the search task and query.
Library translations send only the target language, instructions and an excerpt of the bundled course.
Codex runs with a fresh session in a temporary directory. Go controls the vault writes.

## Code tour

| Start here | Responsibility |
| --- | --- |
| `main.go`, `api.go` | Startup, HTTP routes, one writer, stale request checks |
| `vault.go` | Vault initialization, reading files, validating records, atomic file replacement |
| `paths.go`, `sources.go` | Plan drafts, lesson validation, exercises, document import |
| `courses.go`, `courses/` | Embedded library, catalog checks and batched translation |
| `practice.go` | Submission, feedback, retry, follow-ups, discussions and review intervals |
| `knowledge.go`, `codex.go` | Interviews, shared context, suggestions, prompt boundaries and CLI invocation |
| `web/src/App.vue`, `store.ts`, `types.ts` | Workspace layout, navigation, HTTP actions and data types |
| `web/src/study`, `library`, `knowledge`, `components` | Practice, editors, map and shared UI |
| `web/src/activities/` | Registry, lazy-loaded models, historical maps, atlas data and localization |
| `web/tests/activities.test.mjs` | Offline numerical, geometry, game and country profile checks |
| `starter/` | Initial files copied into a new vault |

The browser sends the answer and requests feedback in separate operations. This is what lets it show the saved
answer and retry after a CLI failure. Go writes a temporary file beside the target, flushes it, closes it and
renames it into place. A vault revision protects against stale tabs and edits made while the tutor was thinking.

Run `make check` for UI type-checking, the production build, activity tests, Go vet and race-enabled tests.
`npm --prefix web test` runs the model and atlas checks separately. `go test ./...` runs the backend tests with
temporary vaults and a fake tutor, without a network or login. For frontend development run `npm --prefix web run dev`
with the Go app on its default port. The dev server proxies `/api` to Go.
