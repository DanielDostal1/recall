# Recall

Recall is a local study app. Choose from **14 courses** or turn your own material into a learning path. Read a
lesson, test a prediction, then explain the idea from memory. Compare your reasoning with a worked answer or ask
an optional AI tutor for feedback.

![Recall's course library, including both Czech courses and the natural sciences](docs/images/library.webp)

Try a country-finding game, trace a red blood cell, inspect a historical map or compare two launches.
Flashcards, quizzes and self-checks feed a review queue. The
[knowledge map](docs/COURSES.md#connect-two-subjects) connects lessons across subjects.
Recall keeps your editable materials, answers and review dates in a folder called a **vault**.
You can read the Markdown and JSON files in an editor or copy the folder to another machine.

[Course guide](docs/COURSES.md) · [Activities](docs/ACTIVITIES.md) · [Authoring API](docs/ACTIVITIES.md#local-api)
· [Run guide](docs/RUNNING.md)

## Quick start

Install **Git**, **Go 1.26 or later**, **Node.js 24** with **npm**, and **Make**.
The original courses, activities and local practice work without an AI account.

```sh
git clone https://github.com/DanielDostal1/project-learn-like-a-god.git
cd project-learn-like-a-god
make run
```

Open [http://127.0.0.1:8080](http://127.0.0.1:8080). The first build downloads dependencies, compiles the browser
interface, and embeds it in the `recall` executable. Press Ctrl+C to stop the server. Run `./recall` to start it
again, or `make run` to rebuild after changing the code.

## Try a course

1. Open **Course library**. Search by subject, lesson or activity. Select a course and expand any lesson to read it.
2. Keep the original language and choose **Add course** to save an editable copy. You can also ask Codex to
   [draft a separate translation](docs/COURSES.md#course-languages). Your other paths and practice history stay intact.
3. In **Thinking in maps**, try **Activity** on the Europe lesson. Find a country on the map or choose its location
   in words. Compare the correct location with your guess, then retry the places you missed.
4. Choose **Teach back**. Write an explanation and select **Self-check**. Recall saves it first, then reveals a
   worked answer. Rate your reasoning and open **Review queue** to see when to try again.

![A country-finding round in the European atlas](docs/images/europe.webp)

**Česky:** V **Course library** najdeš kurzy **Cesta do středu Země** a **Astronomie lidem**. Vyber kurz,
ponech češtinu a klikni na **Add course**. Lekce, úlohy, řešení i aktivity jsou v češtině.

The [course guide](docs/COURSES.md) covers computing, biology, astronomy, geology, physics, psychology, statistics,
history and geography. The default vault also starts with short Go, SQL and data structures paths.

## Study your own material

1. In **Sources**, paste notes, upload a Markdown or text file, or import a public web page. PDF imports require
   Poppler's `pdftotext` and a PDF with selectable text.
2. Click **+** beside **Learning paths**, set **Course language** before drafting, choose sources and enter a goal.
   Write your own lessons or ask the tutor for a draft. Review the lessons and choose **Save path**.
3. Use **Teach back** for feedback on an explanation, or practice with cards and quizzes. Recall saves your
   explanation before contacting the tutor, so you can retry interrupted feedback without losing your answer.

![Teach back with a Go exercise, a sample explanation and the lesson list](docs/recall.png)

### Optional AI tutor

Install the [Codex CLI](https://developers.openai.com/codex/cli/) and run `codex login` in your terminal.
Use `codex login status` to check that you're signed in. Recall uses this login for feedback, lesson drafts, exercise
generation, course translation and other AI actions. Reading, editing, self-checks, activities, existing cards,
quizzes and scheduling work locally after the first build.

**Privacy:** The server listens on `127.0.0.1`. Tutor requests can send source excerpts, your answers, the tutor
profile, and relevant learning history to Codex. Library translation sends the bundled course in batches and your
target language, without vault history or personal sources. Web search sends your query to Codex. Importing a URL
or opening a reference contacts the site directly. Choose material you're comfortable sharing.

## Vaults

By default, Recall opens `./vault/` in the current directory. The repository ignores this folder at its root.
To start without example lessons, pass a new directory outside the repository:

```sh
./recall ~/my-study-notes
```

Use the same path to resume. Run only one instance per vault. See the [run guide](docs/RUNNING.md) for the file
layout, how to change the port, and how to build without Make.

## Contributing

Read the [code tour](docs/RUNNING.md#code-tour) and [development guidelines](AGENTS.md). Run `make check` to
type-check and build the UI, test the scientific models and maps, run `go vet`, and test the backend with the race
detector. The race detector needs cgo and a C compiler. Tests use temporary vaults and a fake tutor.
For lesson design, see the [activity registry and authoring contract](docs/ACTIVITIES.md).

When reporting a bug, include steps to reproduce it with the starter lessons or a small example. Keep personal
notes, imported documents, and credentials out of issues and pull requests.

## License

Recall is available under the [MIT License](LICENSE). See [map credits and licenses](web/public/map-credits.txt)
for the geographic data, historical sources and mapping software.
