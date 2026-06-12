---
name: video-config
description: Configure or write the video generation request and story script (avatar, voice, dimensions, background, story text) for the HeyGen cronjob. Use when the user wants to change what video gets generated, write a new story, or pick avatars/voices.
---

# Video Configuration

Video generation parameters are built in `createVideoRequest()` in
`main.go`. The narration script comes from `STORY_TEXT` or `STORY_FILE`
(env vars), not a hardcoded string.

## Content blueprint

All videos should follow `VIDEO_BLUEPRINT.md`:

- **Duration**: 10-30 seconds (~25-70 Hindi words at `Voice.Speed` 0.9-1.1)
- **Language**: Hindi voice + Devanagari script for `STORY_TEXT`/`STORY_FILE`
  and captions
- **Avatar**: themed around Indian history/culture (traditional attire,
  historical figures, culturally-inspired styles)
- **Background**: matches the story's setting (themed image or simple color)
- **Content**: rooted in Indian history, mythology, folklore, or culture;
  one self-contained idea; respectful, non-controversial tone

## Discovering avatars and voices

```bash
curl -X GET "https://api.heygen.com/v2/avatars" -H "X-Api-Key: $HEY_GEN_AUTH_KEY"
curl -X GET "https://api.heygen.com/v1/voices" -H "X-Api-Key: $HEY_GEN_AUTH_KEY"
```

Pick a Hindi voice ID and an avatar matching the Indian history/culture theme.

## Editing `createVideoRequest()` in `main.go`

Fields to set:

- `Character.AvatarID` / `AvatarStyle` — chosen avatar
- `Voice.VoiceID` — Hindi voice ID
- `Voice.Speed` — keep within 0.9-1.1
- `Dimension.Width` / `Height` — 1280x720 (dev) or 1920x1080 (production)
- `Background.Type` / `URL` — `"image"` with a themed URL, or `"color"`
- `Test` — `true` during development (no credits consumed), `false` only
  for production runs
- `Caption` — `true` if Hindi captions are desired

## Writing the story

Set `STORY_TEXT` (inline) or `STORY_FILE` (path to a file) with a short Hindi
script (~25-70 words) covering one self-contained moment from Indian history,
mythology, folklore, or culture. Use the checklist at the end of
`VIDEO_BLUEPRINT.md` before generating.
