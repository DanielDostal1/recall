# Recall

Recall is a local study app that turns your notes into lessons you can revisit. Read a source, close it, and try to
explain the idea in your own words. An optional AI tutor can compare your explanation with the source and ask a
follow-up based on what you missed.

![Recall's Teach back view with a Go exercise, a sample explanation, and the lesson list](docs/recall.png)

You can also practice with flashcards and quizzes, see what's due for review, and explore connections between
lessons on a knowledge map. Recall keeps your materials, answers, and review dates in a folder called a **vault**.
You can read the Markdown and JSON files in an editor or copy the folder to another machine to continue studying.

## Quick start

Install **Git**, **Go 1.26 or later**, **Node.js 24** with **npm**, and **Make**.
You can try the starter lessons without an AI account.

```sh
git clone https://github.com/DanielDostal1/project-learn-like-a-god.git
cd project-learn-like-a-god
make run
```

Open [http://127.0.0.1:8080](http://127.0.0.1:8080). The first build downloads dependencies, compiles the browser
interface, and embeds it in the `recall` executable. Press Ctrl+C to stop the server. Run `./recall` to start it
again, or `make run` to rebuild after changing the code.

**Try a card:** Open **Go fundamentals → Slices and backing arrays**, choose **Flashcards**, and try to answer
before selecting **Reveal answer**. Rate your recall, then open **Review queue** to see when the card will come
back. The starter vault also includes SQL and data structures.

## Study your own material

1. In **Sources**, paste notes, upload a Markdown or text file, or import a public web page. PDF imports require
   Poppler's `pdftotext` and a PDF with selectable text.
2. Click **+** beside **Learning paths**, choose your sources, and enter a goal. Write your own lessons or ask
   the tutor for a draft. Review the lessons and choose **Save path**.
3. Use **Teach back** for feedback on an explanation, or practice with cards and quizzes. Recall saves your
   explanation before contacting the tutor, so you can retry interrupted feedback without losing your answer.

### Optional AI tutor

Install the [Codex CLI](https://developers.openai.com/codex/cli/) and run `codex login` in your terminal.
Use `codex login status` to check that you're signed in. Recall uses this login for feedback, lesson drafts, exercise
generation, and other AI actions. Reading, editing, practicing existing cards and quizzes, and scheduling reviews
work locally.

**Privacy:** The server listens on `127.0.0.1`. Tutor requests can send source excerpts, your answers, the tutor
profile, and relevant learning history to Codex. Web search sends your query to Codex. Importing a URL contacts
the site directly. Choose material you're comfortable sharing with those services.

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
type-check and build the UI, run `go vet`, and test the backend with the race detector. The race detector needs
cgo and a C compiler. The tests use temporary vaults and a fake tutor.

When reporting a bug, include steps to reproduce it with the starter lessons or a small example. Keep personal
notes, imported documents, and credentials out of issues and pull requests.

## License

Recall is available under the [MIT License](LICENSE).
