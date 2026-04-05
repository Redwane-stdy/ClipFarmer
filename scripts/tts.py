#!/usr/bin/env python3
"""Generate speech audio from text using edge-tts.
Usage: python3 tts.py "<text>" <output.mp3> [voice]
Default voice: en-US-ChristopherNeural
"""
import sys
import asyncio
import edge_tts

async def main():
    if len(sys.argv) < 3:
        print("Usage: tts.py <text> <output.mp3> [voice]", file=sys.stderr)
        sys.exit(1)

    text = sys.argv[1]
    output = sys.argv[2]
    voice = sys.argv[3] if len(sys.argv) > 3 else "en-US-ChristopherNeural"

    communicate = edge_tts.Communicate(text, voice, rate="+5%", pitch="+5Hz")
    await communicate.save(output)
    print(f"OK: {output}", file=sys.stderr)

if __name__ == "__main__":
    asyncio.run(main())
