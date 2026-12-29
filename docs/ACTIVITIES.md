# Attaching an activity to a lesson

The path editor and tutor use the same [registry](../web/src/activities/registry.json).
`GET /api/activities` returns it as JSON on the local server. Keys are stable IDs. Values contain the
display `title` and specific conditions of `use`. Reading the registry does not open a vault file or call a model.

## Authoring contract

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
