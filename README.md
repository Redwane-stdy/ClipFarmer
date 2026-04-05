<p align="center">
  <img src="https://img.shields.io/badge/ClipFarmer-v1.0-black?style=for-the-badge&labelColor=000000" alt="ClipFarmer"/>
</p>

<h1 align="center">🎬 ClipFarmer</h1>

<p align="center">
  <strong>Turn long videos into viral TikTok clips — automatically.</strong>
  <br/>
  Detects key moments, syncs SFX to beats, adds visual effects, outputs 9:16 ready-to-post clips.
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go"/>
  <img src="https://img.shields.io/badge/FFmpeg-007808?style=flat-square&logo=ffmpeg&logoColor=white" alt="FFmpeg"/>
  <img src="https://img.shields.io/badge/Python-3776AB?style=flat-square&logo=python&logoColor=white" alt="Python"/>
  <img src="https://img.shields.io/badge/yt--dlp-FF0000?style=flat-square&logo=youtube&logoColor=white" alt="yt-dlp"/>
  <img src="https://img.shields.io/badge/PySceneDetect-4B0082?style=flat-square" alt="PySceneDetect"/>
  <img src="https://img.shields.io/badge/edge--tts-0078D4?style=flat-square&logo=microsoft&logoColor=white" alt="edge-tts"/>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/cost-%240%2Fmonth-brightgreen?style=flat-square" alt="$0/month"/>
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-lightgrey?style=flat-square" alt="Platform"/>
  <img src="https://img.shields.io/badge/license-MIT-blue?style=flat-square" alt="License"/>
</p>

---

## How it works

```
INPUT                              OUTPUT
┌──────────────────┐               ┌──────────────────┐
│ Long video (.mp4)│               │ clip_001.mp4     │ 1080x1920
│ Music    (.mp3)  │──▶ ClipFarmer │ clip_002.mp4     │ 9:16
│ SFX dir  (.mp3s) │     ──▶       │ clip_003.mp4     │ ready to post
└──────────────────┘               │ ...              │
                                   └──────────────────┘
```

**Pipeline:**

1. **Analyze** — PySceneDetect finds scene changes, FFmpeg detects audio energy peaks
2. **Select** — Picks the best moments, enforces minimum spacing (`--gap`)
3. **Cut** — Extracts clips around each moment, crops to 9:16 (1080x1920)
4. **Enhance** — Adds music, SFX at beat timestamps, greyscale + skull effect, vignette, speed ramp
5. **Export** — H.264 + AAC, optimized for TikTok/Reels/Shorts

All clips are processed **in parallel** using Go goroutines.

---

## Features

- **Smart moment detection** — scene changes + audio peaks, not random cuts
- **Beat-synced SFX** — sound effects drop exactly on music beats
- **Greyscale + skull effect** — visual punch at every SFX hit
- **Minimum gap enforcement** — no duplicate clips on the same action
- **YouTube URL support** — paste a URL, skip the manual download
- **Parallel processing** — 10 clips on 10 workers simultaneously
- **$0 cost** — no API keys, no cloud, everything runs locally

---

## Tech Stack

| Component | Tool | Role |
|---|---|---|
| <img src="https://img.shields.io/badge/-Go-00ADD8?style=flat-square&logo=go&logoColor=white"/> | **Go** | Orchestration, parallelism, CLI |
| <img src="https://img.shields.io/badge/-FFmpeg-007808?style=flat-square&logo=ffmpeg&logoColor=white"/> | **FFmpeg** | Video cutting, effects, audio mixing |
| <img src="https://img.shields.io/badge/-Python-3776AB?style=flat-square&logo=python&logoColor=white"/> | **Python** | Scene detection, beat detection, TTS |
| <img src="https://img.shields.io/badge/-yt--dlp-FF0000?style=flat-square&logo=youtube&logoColor=white"/> | **yt-dlp** | YouTube video download |
| | **PySceneDetect** | Scene change detection |
| | **edge-tts** | AI voice generation (Microsoft Edge, free) |

---

## Quick Start

### Prerequisites

```bash
# macOS (Homebrew)
brew install go ffmpeg yt-dlp

# Python dependencies
pip install "scenedetect[opencv]" edge-tts numpy Pillow
```

### Install

```bash
git clone https://github.com/youruser/clipfarmer.git
cd clipfarmer
go build -o clipfarmer .
```

### Generate the skull overlay (one time)

```bash
python3 -c "
from PIL import Image, ImageDraw, ImageFont
import os
img = Image.new('RGBA', (400, 400), (0, 0, 0, 0))
draw = ImageDraw.Draw(img)
font = ImageFont.truetype('/System/Library/Fonts/Apple Color Emoji.ttc', 200)
draw.text((50, 50), '☠', fill=(255, 255, 255, 255), font=font)
os.makedirs('assets', exist_ok=True)
img.save('assets/skull.png')
"
```

### Run

```bash
# From a local video
./clipfarmer --video input/match.mp4 --music input/song.mp3 --sfx input/sfx/ --n 10

# From a YouTube URL
./clipfarmer --url "https://youtube.com/watch?v=..." --music input/song.mp3 --sfx input/sfx/ --n 10
```

Clips are saved in `output/`.

---

## Usage

```
./clipfarmer [flags]

FLAGS:
  --video <path>     Path to source video file
  --url <url>        YouTube URL (alternative to --video)
  --music <path>     Path to background music file
  --sfx <path>       Directory containing SFX files (.mp3/.wav)
  --n <int>          Number of clips to generate (default: 10)
  --workers <int>    Parallel workers (default: 4)
  --gap <seconds>    Minimum spacing between clips (default: 30)
  --min <seconds>    Minimum clip duration (default: 15)
  --max <seconds>    Maximum clip duration (default: 45)
  --speed <float>    Speed multiplier (default: 1.1)
  --output <path>    Output directory (default: output)
```

### Examples

```bash
# 10 clips from a football match summary, 30s apart
./clipfarmer --url "https://youtube.com/watch?v=abc123" \
  --music input/hype.mp3 --sfx input/sfx/ --n 10 --gap 30

# 20 clips, 8 parallel workers, longer clips
./clipfarmer --video input/full_match.mp4 \
  --music input/music.mp3 --sfx input/sfx/ \
  --n 20 --workers 8 --min 20 --max 60

# Quick test, 3 short clips
./clipfarmer --video input/test.mp4 \
  --music input/song.mp3 --sfx input/sfx/ \
  --n 3 --min 8 --max 15 --gap 10
```

---

## Project Structure

```
clipfarmer/
├── main.go                  # CLI entry point
├── pipeline/
│   ├── analyzer.go          # Scene detection + beat analysis + moment selection
│   ├── cutter.go            # FFmpeg clip extraction + 9:16 crop
│   ├── enhancer.go          # Music, SFX, greyscale+skull effect, vignette
│   ├── downloader.go        # yt-dlp wrapper
│   └── processor.go         # Goroutine worker pool
├── scripts/
│   ├── scene_detect.py      # PySceneDetect → JSON timestamps
│   ├── beat_detect.py       # FFmpeg + numpy → JSON beat timestamps
│   └── tts.py               # edge-tts → MP3 voice
├── assets/
│   └── skull.png            # Skull overlay for effects
├── input/                   # Drop your videos, music, SFX here
│   └── sfx/                 # Sound effects (.mp3/.wav)
├── output/                  # Generated clips land here
└── go.mod
```

---

## How to get assets

### Music (royalty-free)
- [Pixabay Music](https://pixabay.com/music/) — free, no attribution
- [YouTube Audio Library](https://studio.youtube.com/channel/audio) — free for creators

### SFX
- [Freesound.org](https://freesound.org) — search "vine boom", "crowd roar", "goal horn"
- [Mixkit](https://mixkit.co/free-sound-effects/) — free SFX library

### Videos
- Use `--url` to download directly from YouTube
- Or drop `.mp4` files in `input/`

---

## Pipeline Visualization

```
                    ┌─────────────────┐
                    │   YouTube URL   │
                    │   or local .mp4 │
                    └────────┬────────┘
                             │
                    ┌────────▼────────┐
                    │    ANALYZE      │
                    │ scene_detect.py │──▶ scene timestamps
                    │ beat_detect.py  │──▶ beat timestamps
                    └────────┬────────┘
                             │
                    ┌────────▼────────┐
                    │     SELECT      │
                    │ merge + rank    │
                    │ enforce --gap   │
                    └────────┬────────┘
                             │
              ┌──────────────┼──────────────┐
              │              │              │
        ┌─────▼─────┐ ┌─────▼─────┐ ┌─────▼─────┐
        │  Worker 1  │ │  Worker 2  │ │  Worker N  │
        │  cut+enhance│ │  cut+enhance│ │  cut+enhance│
        └─────┬─────┘ └─────┬─────┘ └─────┬─────┘
              │              │              │
              ▼              ▼              ▼
         clip_001.mp4   clip_002.mp4   clip_N.mp4
```

---

## Contributing

**ClipFarmer is open source and actively looking for contributors.**

The 2026 World Cup kicks off **June 11** — and the video editing pipeline needs to be sharper by then. The core works, but the effects, transitions, and detection need serious upgrades to produce truly viral content.

**PRs are welcome on anything that makes the clips better:**

- Better moment detection (ML-based highlight scoring, crowd noise detection)
- New visual effects (zoom punch, shake, flash, speed ramp, glitch)
- Beat-synced transitions between clips (cuts that land on the beat)
- Subtitle support (word-level highlight, TikTok caption style)
- Better audio mixing (ducking, compression, normalization)
- Multi-platform export (YouTube Shorts, Instagram Reels)
- Batch processing improvements & performance

If you have ideas, open an issue. If you have code, open a PR. All skill levels welcome — from FFmpeg wizards to first-time contributors.

**Let's ship the best clip pipeline before kickoff.**

---

## License

MIT

---

<p align="center">
  <sub>Open source. Built for the 2026 World Cup content wave. Ship clips, not excuses.</sub>
</p>
