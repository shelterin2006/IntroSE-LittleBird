# Source to Database Mapping

Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

| Private intermediate | FG02 storage | Status |
| --- | --- | --- |
| dataset/test/part | lessons.slug/toeic_part/skill | Stable slug, draft only |
| Part 5 prompt | questions.prompt | Exact reviewed sentence; blank retained |
| options A-D | question_options.label/text | Four distinct nonempty choices |
| correctOptionLabel | answer_keys.correct_option_id | Resolves within the same question |
| explanation | questions.explanation | Exact provided content, never generated for ETS |
| source ID/page/checksum/review | Private sidecar JSON | Not a public description field |
| groups/resources/transcripts/images | No lossless current destination | JSON retained, import rejected |
| shared passages/blank/insertion links | No lossless current destination | Parts 6-7 blocked |

Format is separate from SINGLE_CHOICE. Only SENTENCE_COMPLETION Part 5 can reach the current
importer. Current FG02's flat passage/audio_url fields do not satisfy revised FG04 resource
versions or protected Part 1/2 projection. No migration or upstream HTTP contract was changed.
Smallest future design is versioned groups/resources/membership, protected spoken content and
transcripts, explicit blank/insertion links and provenance/rights review. FG02 and FG04 owners
must approve their authoring/consumer contracts before schema implementation; FG03 must review
group selection and retention. No approved shared OpenAPI was found for the extended engine.
