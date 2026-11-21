# Dataset Quality Report

Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

The user's development-use confirmation supersedes the earlier source-download block. All 38
files were downloaded and inspected. Extraction generated 36 UTF-8 TXT files, page/block JSON,
1,392 image objects and metadata for both MP3s. Original source bytes remain unchanged.

OCR runs only for the 924 PDF pages with no embedded text, using locally installed Tesseract
5.5.0 (English, 200 dpi, up to four workers). Outputs include per-word boxes/confidence and
source checksums. Every OCR page remains needsReview=true; command success is not accuracy
approval. The two explanation files with 127 suspect-encoding pages require separate review;
English OCR is not a substitute for a missing Vietnamese OCR model.

Answer-key extraction produced 2,000 unique (testNumber, questionNumber) records, exactly 200
per Test across Listening and Reading. Keys are associated using explicit TEST headers,
question numbers and adjacent labelled answer cells in PDF coordinates, never TXT ordering.
The geometry parser is tested with shuffled synthetic word order and missing-header rejection.

Part 5 candidate JSON retains OCR source text, page/checksum, tentative options and joined
source-key provenance. Candidates remain rejected until source/OCR accuracy and explanations
are verified. Missing question IDs are explicitly reported, not guessed from nearby positions.
No ETS question is declared educationally reviewed or ready for publication.

Audio segments: 0; reliable question/group boundaries are not supplied. Test 3-10 audio is absent.
Original Reading passages, images and transcripts are retained in page/resource outputs; reviewed
group membership and blank/insertion mappings remain unresolved. Current flat FG02 storage
cannot preserve Parts 1-4/6-7 correctly, so those formats remain blocked from database import.

The original pilot remains 1 valid Part 5 question and 0 rejected records. It is distinct from
all ETS candidate and source-processing counts. No LLM guessed an answer or explanation.

## Completed processing and import boundary

Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

OCR completed 924/924 textless pages, zero command failures; 34 combined OCR/embedded-text TXT
files were generated in addition to the 36 baseline extraction TXT files. These remain unreviewed.
The conservative Part 5 parser recognized 168 candidates across Tests 1-10: 19,17,16,16,16,16,16,
18,16,18 respectively. Of 300 expected Part 5 identities, 132 were not recognized by the parser;
this is an extraction/layout gap, not evidence that the questions are absent from the PDFs.
All 168 candidates remain rejected: 134 have unverified option structure, all 168 lack reviewed
explanations, verified blank mapping and source-review references. No answer or missing prompt
was guessed to make a record pass. Official answer keys are joined by test/question identity.

Two Test 1 LC DOCX versions also differ in extracted text (15,729 versus 15,735 characters).
No version was silently selected. Reliable segmentation, reviewed passage/group mappings,
blank normalization preserving original text, verified OCR and explanations remain required.
ETS database imports: 0. The prior original pilot's idempotent draft import remains valid evidence.
