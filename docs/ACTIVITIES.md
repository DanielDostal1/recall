# Lesson activities

Open a [course](COURSES.md), choose a lesson with an activity and select **Activity**. Each model starts
with something to predict, locate or explain. Use **Teach it back** when you can explain what happened.
The controls work locally in English, Czech and Slovak. Leaving the tab resets the experiment or game.

**For authors and agents:** [Choose an activity](#authoring-contract) · [Local API](#local-api) ·
[Implement a model](#implementing-another-model)

## Maps and country games

In *Thinking in maps*, **Europe by neighbours** starts a round of **Find countries**. Select the named
country on the map or open **Choose a location in words** for three descriptions. Each round draws ten
different countries. A ring shows the target and a cross marks a wrong guess. Read the clue and fact,
then select **Next**. **Retry missed** deals just the countries you missed, with a fresh score.

![A ten-country round in Europe](images/europe.webp)

**World regions from the coast in** opens **Explore**. Pick a country, use the list or choose
**Random country**. The map moves to that location. Trace a route to the nearest sea, then open
**Read more** for the source behind the fact. Source links need an internet connection.

![The world atlas with the region selector and the two modes](images/world-atlas.webp)

Both activities offer the whole world and five regions. Dots mark small countries. Select a tight cluster
to zoom in, then drag or select a dot. Use **+**, **−** and **Reset view** to adjust the map. The country
list and location descriptions work without precise pointing. With reduced motion enabled the view changes
immediately.

![Czechia selected, with a location clue and a short history of the Charles Bridge](images/atlas-detail.webp)

The practice set covers [193 UN members](https://www.un.org/en/about-us) and the
[two observer states](https://www.un.org/en/about-us/non-member-states). The
[UN M49](https://unstats.un.org/unsd/methodology/m49/) grouping gives 54 in Africa, 35 in the Americas,
48 in Asia, 44 in Europe and 14 in Oceania. Russia is in Europe; Cyprus and Türkiye are in Asia.
This statistical grouping differs from EU membership. The map uses Equal Earth globally and an azimuthal
equal-area projection for Europe. Locations are practice points, not necessarily capitals.

Outlines come from [Natural Earth](https://www.naturalearthdata.com/about/disputed-boundaries-policy/)
at 1:50 million. Tuvalu uses a point at Funafuti. Crimea appears with Ukraine per
[UN General Assembly resolution 68/262](https://docs.un.org/en/A/RES/68/262). Simplified borders, grey
territories and the selection of practice targets should never be used to settle sovereignty or infer historical
boundaries. See [map credits and licenses](../web/public/map-credits.txt).

## Reading a historical map

*Who set the terms of trade?* uses two contemporary sources from the Library of Congress,
Geography and Map Division. Both activities include local image details and a link to the original.

- **Who kept Manila connected?** (`manila-1734`). Select the ships, the Pasig River, the street scene or
  the dedication on [the 1734 chart](https://www.loc.gov/item/2013585226/). Enlarge a detail, make an
  observation, then open **Compare your interpretation**. What record would you need to count voyages?

![The 1734 chart and an enlarged plan of Manila](images/manila-1734.webp)

- **Haiti: Who drove emancipation?** (`saint-domingue`). North is at the bottom of
  [the 1786 map of the plain behind Cap-Français](https://www.loc.gov/item/73695940/). Look inland from the
  port and consider whose work the parcels conceal. Reconstruct the sequence from the 1791 uprising to
  independence in 1804. Distinguish political rights, local emancipation, abolition and sovereignty.

![A detail of the 1786 map alongside the partially completed timeline](images/saint-domingue.webp)

## Anatomy and physiology

**Follow a blood cell** (`circulation`) in *Human physiology in motion* is a front view, with the body's
right on the left of the screen. Choose any of ten stops, or use **Next**. **Predict the next stop**
hides the arrows. Start at the calf and return to it. Explain why the pulmonary artery carries blood with
less oxygen than the pulmonary vein.

![The lung and heart circuit with the pulmonary artery selected](images/circulation.webp)

**Oxygen on a climb** (`oxygen-body`) connects a clickable figure to three steady rides. Choose a body
part on the figure or use its label. Compare B and C. Both deliver 2,340 mL of O₂ per minute, but the
amount taken up rises from 780 to 1,404. Trace the difference to the returning blood. These are illustrative
whole-body averages for learning the Fick principle.

![Body map and the oxygen balance during exercise](images/oxygen-body.webp)

## Physics and statistics

**Projectile motion** (`projectile`) in *Predicting motion*. Keep both speeds at 20 m/s. Predict which ball
will arrive first, then play, pause or drag through time. At 30° and 60° the throws tie at about 35.31 m.
The launch and landing heights are equal, gravity is constant and drag is omitted. With reduced motion,
**Step** advances by a tenth of a second.

![The two trajectories at the same instant, with flight times and distances](images/projectile.webp)

**How reliable is a flag?** (`base-rates`) in *Statistics for everyday claims*. Count true and false
alarms in a batch of 10,000 tiles. Hold the detector rates fixed and change the fraction cracked from
1% to 10%. The share of flagged tiles that are cracked rises from 31.25% to 83.33%. What happens if
the machine flags nothing?

![Flagged tiles with the shipment, conditional rates and expected counts](images/base-rates.webp)

## Astronomy

**Phases of the Moon** (`moon-phases`) in *How we know the sky* and *Astronomie lidem*. Compare the orbital
view with the view from Earth. At both quarters half the disk is lit. Use the approximate time of highest
altitude to distinguish the two. The model omits eclipses and uses a circular orbit and local solar time.

![Orbital and sky views of a waxing Moon in Czech](images/moon-phases.webp)

**Telescope resolution** (`telescope`) in *Astronomie lidem*. Try 10 cm and 20 cm apertures at 550 nm.
Doubling the diameter quadruples the collecting area and halves the diffraction limit. Increase the seeing
to 1.5 arcseconds. The sketch represents two equally bright stars one arcsecond apart; the estimated limit
is the larger of the Rayleigh angle and the seeing.

![Two stars resolved after increasing the aperture](images/telescope.webp)

## Geology

**An isotope clock** (`half-life`) in *Cesta do středu Země*. Begin with 128 parent nuclei and no daughters.
Move forward three half-lives. Count the parents and daughters, then explain why fewer nuclei decay during
each interval. Counts are expected values for a closed system with one stable daughter per decay.

![An isotope clock showing 16 parents after three half-lives](images/half-life.webp)

**Inside Earth** (`earth-interior`). Select a layer or move the depth slider. Compare the wave speeds
immediately above and below 35, 2,890 and 5,150 km. The diagram interpolates between rounded samples of the
[iasp91 seismic velocity model](https://github.com/obspy/obspy/blob/master/obspy/taup/data/iasp91.tvel).
The crust here is 35 km thick; its actual thickness varies. This is a radial section, not a local survey.

![An Earth section in Czech showing the absence of shear waves in the liquid outer core](images/earth-interior.webp)

## Authoring contract

The path editor and tutor use the same [registry](../web/src/activities/registry.json).
`GET /api/activities` returns it as JSON on the local server. Keys are stable IDs. Values contain the
display `title` and specific conditions of `use`. Reading the registry does not open a vault file or call a model.

Omit `activity` by default. Choose a single ID when a learner can use that exact model to test a prediction,
trace a process or locate a place required by the objective. For example, comparing equal-speed launches at
complementary angles warrants a projectile experiment. A lesson on units, or a historical event that happens
to take place in Europe, can stand on its own. Modern country outlines can mislead readers about past borders.

These are fields on **one lesson** in `lessons`, alongside its existing ID, title, objective, tags and exercises:

```json
{
  "reading": "For a level throw without drag, range is forward speed times flight time. Try two launch angles.",
  "activity": "projectile",
  "question": "If A flies for 2 s at 8 m/s forward and B for 4 s at 4 m/s forward, which lands farther out?",
  "check": "They tie at 16 m. Doubling the flight time exactly offsets halving the forward speed."
}
```

- `activity` is an optional string. Omit it or clear the selection for none. No options, scripts, markup, URLs,
  file paths or third-party frames. A path with an unknown ID fails validation before saving.
- `check` is optional Markdown. Solve the exact teach-back question, include units and conditions, and explain
  why. Review the model answer whenever the question changes. It is revealed after the learner saves an answer.
  Keep the reading and every exercise usable without the activity, network or tutor.
- The planner may add **at most one** new attachment per draft and should preserve relevant existing ones.
  A human can attach activities independently to different lessons. Give a reason to use each one. Avoid
  repeating a widget just because the next lesson has similar tags.
- Activities run locally. Their controls, scores and observations are transient. Tutors should ask what the
  learner observed. A click supplies no evidence of recall. Regular exercises and self-checks schedule reviews.

In the path editor, open **Reading, question, activity and tags**. Choose **None** to remove an attachment.
If you change a question, check its model answer again. Select **Save path** to keep your edits.

![A Slovak lesson draft with a worked answer and the Moon activity selected](images/authoring.webp)

## Local API

An agent preparing a course can read the registry and draft a plan on the loopback server. Use the port
printed at startup. The following example previews a Slovak course with the optional tutor. It requires a
Codex login and sends the planning request with tutor context. Run it in the browser console on Recall's page.

```js
const activities = await (await fetch('/api/activities')).json()
console.log(activities['moon-phases'].use)
const { revision } = await (await fetch('/api/state')).json()
const response = await fetch('/api/plan', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json', 'If-Match': revision },
  body: JSON.stringify({
    path: { id: '', title: 'Mesiac', goal: 'Rozlíš obe štvrte.', language: 'sk', sources: [], lessons: [] },
    instructions: 'Navrhni tri lekcie. Pri fázach zváž moon-phases. Nechaj ma predpovedať čas kulminácie.'
  })
})
if (!response.ok) throw new Error(await response.text())
const draft = await response.json()
console.log(draft)
```

`POST /api/plan` returns a draft. You can also prepare the same JSON locally without a tutor. For a new path
set `id` to `""`, give new lessons empty or unique IDs, and use only source IDs already in the vault.
Follow [the path schema](../web/src/types.ts). To enroll an original from `GET /api/courses`, clear **only**
the top-level course ID; its lesson IDs identify the edition.

After review and authorization, submit the path object itself to `POST /api/path` with the same headers and
revision. Success returns a JSON string containing the path ID. On `409`, check for another running action or
changed work and review a fresh snapshot before retrying. On `422`, correct the reported problem. For an edit,
retain the path ID, practiced lesson IDs and exercise order. Go validates and writes the file.

For example, to prepare an edit without using the tutor, read `GET /api/state`. Find the path in `paths` by
its `id`, then the lesson in `lessons` by its `id`. Set `lesson.activity = 'moon-phases'` only after checking
that the learner needs the orbital and sky views. To detach it, use `delete lesson.activity`. Submit the entire
edited path with the revision from that same snapshot. A partial path can drop unpracticed lessons.

## Implementing another model

1. Check for an existing activity and a reliable worked example. Add a stable key, English title and precise
   `use` guidance to the registry. Include Czech and Slovak titles in `web/src/activities/language.ts`.
2. Register a local lazy-loaded component in `Activity.vue`. Accept the course language. Provide keyboard
   controls, a text equivalent, units, assumptions and a reduced-motion option for moving illustrations.
   Keep state component-local and leave all practice writes to the study flow.
3. Add a known result and a boundary case to `web/tests/activities.test.mjs` as appropriate. Confirm the
   attachment fits its reading, check all three languages and run `make check`. Record sources and licenses
   for new data, then update this guide with a screenshot.
