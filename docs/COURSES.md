# Studying with Recall

Open **Course library** in any vault. Search for a subject, lesson title, tag or activity. For example, try
`projection`, `oxygen`, `telescope` or `cesta do stredu`. Czech accents are optional in this search.
Open a course and expand a lesson to read it before adding anything.

![The geology syllabus with a language choice and expandable readings](images/outline.webp)

**Add course** saves an editable path and opens the first reading. A course can be added once per language.
Choose **Open course** to return to the first lesson without completed practice, or click a particular lesson
in the outline. Check marks count lessons with at least one completed attempt, even if you rated it **Again**.
Your vault retains its own version when the library changes.

After adding a course, use **Search vault** (Ctrl+K or Cmd+K) to return to a path or find one lesson by
title or tag. Try `cesta do stredu` for the whole geology path or `izotopove hodiny` for the dating lesson.
Press Enter to open the first result.

![Vault search finds Cesta do středu Země without accents](images/vault-search.webp)

## What to study

The 14 courses contain **149 lessons**, **532 flashcards** and **344 quiz questions**. Each lesson includes
a reading with references, a challenge to attempt from memory and a worked answer. Thirteen lessons also have
an [interactive activity](ACTIVITIES.md). The two astronomy courses share the Moon model.
The following links open the source files. In the app, search for the course title.

### Česky

- **[Cesta do středu Země](../courses/zeme.json)** · CORE187 · 22 lekcí. Začni vznikem prvků, pak zkus
  určit pořadí geologických událostí a stáří minerálu. Pomocí seismických vln zjisti, co se skrývá pod kůrou.
  Sleduj, jak se pohyb desek projevuje v horninách i na povrchu. Kurz vychází z deseti přednášek, včetně
  částí 4A a 4B. V části **K opakování** najdeš čísla snímků nebo stran a odkazy k ověření.
- **[Astronomie lidem](../courses/lidem.json)** · CORE125 · 23 lekcí. Co ti prozradí stín tyče, čas východu
  Měsíce nebo čáry ve spektru? Od pozorování oblohy se dostaneš k životu ve vesmíru, rozpínání vesmíru
  a riziku srážky s planetkou. Odkazy **K opakování** tě zavedou k příslušným stránkám jedenácti přednášek
  a skript *Astronomie lidem*. Strany se počítají od první strany PDF.

![Česká lekce z kurzu Astronomie lidem s příkladem a odkazy](images/read.webp)

These are original study guides. The readings explain the reasoning and supply the data needed for practice.
The lecture files, textbook and private notes are not distributed. Use the lecture references with your own copies.
Some linked readings are in English. Where the course materials simplify or disagree with current evidence,
check the assumptions and the independent source beside the example.

### Natural sciences

- **[Predicting motion](../courses/physics.json)** · 8 lessons. Reconstruct motion from snapshots, predict
  a landing point and decide when to use forces, energy or momentum.
- **[Human physiology in motion](../courses/biology.json)** · 9 lessons. Trace a blood cell, follow oxygen
  into a working muscle and explain how the body regulates water and blood pressure.
- **[How we know the sky](../courses/astronomy.json)** · 10 lessons. Connect angles, brightness and spectra
  to distances and velocities. This is a separate observational course from *Astronomie lidem*.

### People, places and evidence

- **[Thinking in maps](../courses/geography.json)** · 9 lessons. Find countries using neighbours and coasts.
  Use rivers, terrain and borders to judge a possible route.
- **[Who set the terms of trade?](../courses/history.json)** · 8 lessons. Read maps, records and testimony
  from 1526–1934. Ask who controlled work, travel and trade, and whose voice a source leaves out.
- **[How we learn and think](../courses/psychology.json)** · 8 lessons. Design a study routine, then test
  it with delayed recall and unfamiliar problems.
- **[Statistics for everyday claims](../courses/statistics.json)** · 8 lessons. Reconstruct denominators,
  judge the strength of a comparison and work out how often an alert is right.

### Computing

- **[Go beyond the happy path](../courses/go-deeper.json)** · 9 lessons. Bound a pipeline, test cancellation
  and distinguish retained memory from allocation traffic. Start here after the starter Go lessons.
- **[Follow a web request](../courses/networking.json)** · 8 lessons. Trace a request and use timing evidence
  to narrow down a slowdown.
- **[Inside a database](../courses/databases.json)** · 9 lessons. Follow a query through indexes and storage,
  then protect a booking against concurrent requests and crashes.
- **[Distributed systems by trace](../courses/distributed.json)** · 9 lessons. Reconstruct events from logs
  and test what a service can promise under delays, retries and crashes.
- **[Systems design: opening day](../courses/design.json)** · 9 lessons. Use the networking, database and
  distributed systems courses to design a booking service. Justify each component with a measurable need.

## A study session

1. **Read** a worked example. Before the last step, predict the result. If the lesson has an **Activity**, change
   one condition and see whether the result fits your explanation. Return to the reading whenever you need it.
2. **Teach back** asks you to apply the idea. Write out the steps, your assumptions and any units.
   **Self-check** saves the explanation, then reveals a worked answer. Compare the reasoning as well as the result.
   If you close the page here, the saved explanation will still be waiting for a rating when you return.
3. Choose **Again**, **Hard**, **Good** or **Easy**. For individual feedback, use **Ask tutor** when submitting
   or **Ask tutor instead** before rating. Both tutor options use Codex. A lesson without a model answer needs a
   tutor for feedback. **History** distinguishes tutor feedback from a self-rating.
4. Try **Flashcards** and **Quiz** without reopening the reading. Each question has its own review date.
   **Review queue** shows upcoming and due practice. A wrong quiz answer returns in ten minutes.

![Separate review dates for a Czech explanation, card and quiz questions](images/reviews.webp)

## Connect two subjects

Add both courses in a pair, practice the first lesson named below, then open **Knowledge map** and check
**Show nearby ideas**. Dashed outlines mark suggestions. Select one to see its course, objective and tags.
**Study this idea** opens the lesson. Exploring the map leaves the review queue unchanged.

- **Geologie a astronomie:** V kurzu *Cesta do středu Země* si vyzkoušej lekci **Kde vznikl kyslík ve vodě?**
  Na mapě vyber **Jak poznat obyvatelný svět** z kurzu *Astronomie lidem*. Obě lekce spojuje spektroskopie.
  Jak poznáš kyslík ve spektru hvězdy? Proč by nález kyslíku v atmosféře planety sám o sobě neprokázal život?
- **Biology and physics:** Start with **What survives the kidney filter?** in *Human physiology in motion*.
  Select **Where will the coupled carts stop?** in *Predicting motion*. Both share the `conservation` tag.
  Draw a boundary around each system. Which quantity are you tracking? What can cross the boundary?

![The knowledge map connects Czech geology and astronomy through spectroscopy](images/knowledge-map.webp)

For a topic outside your current paths, select a studied lesson and choose **Suggest new topics**.
This asks the tutor for ideas. **Plan this topic** opens the editor with the original course language selected.
You can change it before drafting.

## Course languages

**For a new path**, press **+** beside **Learning paths**. Choose **Course language** before **Draft path**.
For example, choose **Slovenčina · Slovak**, set the goal to “Explain why the Moon changes shape” and ask for
a comparison of the two quarters. Review the draft, its worked answers and proposed activities, then **Save path**.
You can also write the lessons yourself.

![Setting Slovak before asking the tutor to plan a course](images/language.webp)

The preference applies to tutor drafts, hints, feedback, follow-ups, discussions and new exercises for this path.
**Match my prompt** leaves the choice to the tutor. **Other language…** accepts a two- or three-letter lowercase
code, optionally followed by a hyphen and two uppercase region letters, for example `pt-BR`. Editing the setting
leaves saved prose, exercises and attempts intact. Activity controls and country profiles use Czech for `cs`
and `cs-CZ`, Slovak for `sk` and `sk-SK`, and English for other languages. App navigation remains in English.

<details>
<summary>Slovensky: Ako vyzerá aktivita na úzkej obrazovke?</summary>

V kurze o Mesiaci vyber **Activity** a porovnaj **Prvú štvrť** a **Poslednú štvrť**.
V oboch prípadoch vidíš polovicu kotúča osvetlenú. Kedy je Mesiac najvyššie na oblohe?

![Prvá štvrť a čas kulminácie v slovenskej lekcii o Mesiaci](images/slovak.webp)

</details>

**For a library course**, choose a language in its outline. The original opens locally. For another language,
choose **Translate draft**. Codex receives the target language and a few lessons at a time from the bundled
edition. This action excludes your vault notes, tutor profile and practice history. It can take several requests.

![Choosing Slovak for a separate edition of the physics course](images/translate.webp)

- Use **Cancel** to interrupt and **Resume translation** to continue from completed batches in the same outline.
  Refreshing, leaving the outline or changing language discards the unsaved draft.
- Expand the translated lessons and **Review exercises and answer keys**. Check terminology, calculations,
  references and the meaning of each choice. Automatic checks cover structure, activity IDs, code, references
  and answer indexes. They cannot establish that a translation is accurate.
- **Add course** saves the complete edition. Each translated lesson has a language suffix in its ID, so reviews
  stay separate. If an ID is already in use in another path, Recall links to the existing work.

## Adding a bundled course

Use an existing [course](../courses/) as the schema. Set `id` to the JSON filename stem, `language` to its
original language and `sources` to `[]`. Start each lesson ID with the course ID and a hyphen. Register its
subject and group in [Courses.vue](../web/src/library/Courses.vue). Keep existing IDs and exercise order stable.

Write a measurable objective and teach it with an example. Check the facts against the cited source, including
what it cannot show. Give enough information to solve a new case with the reading closed. Solve each problem
independently, including plausible wrong answers. Include a worked `check`, two or more tags, at least three
cards and two explained quiz questions per lesson. Set `correct` on every quiz question. Use `0` for the
first choice, `1` for the second and so on. Recall rejects missing, null and out-of-range indexes.
Read the [activity contract](ACTIVITIES.md#authoring-contract) before selecting a model.

`GET /api/courses` returns the complete, validated originals. `POST /api/translate` takes `id`, `language` and
an `offset` starting at zero. Append the returned lessons and advance by their count, up to three per call.
Only `POST /api/path` writes a path. See the [API example](ACTIVITIES.md#local-api) and
[catalog tests](../courses_test.go). Run `make check`, then inspect the new readings and activities in a
temporary vault before committing.
