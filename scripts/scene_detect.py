#!/usr/bin/env python3
"""Detect scene changes in a video file.
Usage: python3 scene_detect.py <video_path>
Output: JSON array of {"time": float, "score": float}
"""
import sys
import json
from scenedetect import detect, ContentDetector

def main():
    if len(sys.argv) < 2:
        print(json.dumps({"error": "Usage: scene_detect.py <video_path>"}))
        sys.exit(1)

    video_path = sys.argv[1]
    scenes = detect(video_path, ContentDetector(threshold=27))

    results = []
    for start, end in scenes:
        results.append({
            "start": round(start.get_seconds(), 3),
            "end": round(end.get_seconds(), 3),
            "duration": round((end - start).get_seconds(), 3),
        })

    print(json.dumps(results))

if __name__ == "__main__":
    main()
