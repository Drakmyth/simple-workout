---
name: exercise-image-generation
description: Create and review consistent male and female instructional exercise images for Simple Workout. Use when adding exercises, preparing image-generation prompts, reviewing generated exercise artwork, or processing approved image assets.
license: MIT
---

# Exercise image generation

Read `references/style-guide.md` and `references/review-checklist.md` before preparing or reviewing an image.

## Workflow

1. Read the exercise definition in the application catalog and confirm the technically correct start and finish positions.
2. Select the canonical model reference from `tools/exercise-images/models/`.
3. Prepare a separate generation prompt for each model variant using the application guidance and requirements in the style guide. Write for a chat-based image generator: refer to the canonical model as the attached image, never imply that the generator can access repository paths.
4. Ask the user to attach the corresponding canonical model image and generate each variant in a separate request. Have them save each result as `reference/exercises/<slug>-<variant>.png`.
5. Inspect the result against every item in the review checklist. Reject technically incorrect form, anatomy, equipment, or framing even when the image looks polished.
6. Run `tools/exercise-images/process.sh` to validate and convert approved source images.
7. Inspect the generated WebP assets under `assets/static/images/exercises/`.
8. Remove temporary source files from `reference/` after the approved WebP assets are preserved.

Do not silently accept uncertain exercise form. Call out the specific concern and request a correction or user decision.
