#!/usr/bin/env python3
"""Detect beats/energy peaks in an audio file using FFmpeg + numpy.
No ML dependencies required - uses FFmpeg's astats filter.

Usage: python3 beat_detect.py <audio_path>
Output: JSON {"bpm": float, "beats": [float, ...]}
"""
import sys
import json
import subprocess
import numpy as np

def get_audio_levels(audio_path, hop_seconds=0.02):
    """Extract audio RMS levels using FFmpeg's volumedetect per frame."""
    cmd = [
        "ffprobe", "-v", "quiet",
        "-f", "lavfi",
        "-i", f"amovie={audio_path},astats=metadata=1:reset=1",
        "-show_entries", "frame_tags=lavfi.astats.Overall.RMS_level",
        "-of", "csv=p=0"
    ]
    result = subprocess.run(cmd, capture_output=True, text=True)
    levels = []
    for line in result.stdout.strip().split("\n"):
        line = line.strip()
        if line and line != "-inf":
            try:
                levels.append(float(line))
            except ValueError:
                levels.append(-100.0)
        elif line == "-inf":
            levels.append(-100.0)
    return np.array(levels)

def detect_beats_from_energy(audio_path):
    """Detect beats by finding peaks in audio energy envelope."""
    # Get duration
    dur_cmd = [
        "ffprobe", "-v", "quiet", "-show_entries",
        "format=duration", "-of", "csv=p=0", audio_path
    ]
    duration = float(subprocess.run(dur_cmd, capture_output=True, text=True).stdout.strip())

    # Extract raw audio as float32 PCM
    cmd = [
        "ffmpeg", "-v", "quiet", "-i", audio_path,
        "-ac", "1", "-ar", "22050", "-f", "f32le", "-"
    ]
    result = subprocess.run(cmd, capture_output=True)
    samples = np.frombuffer(result.stdout, dtype=np.float32)
    sr = 22050

    if len(samples) == 0:
        return {"bpm": 0, "beats": []}

    # Compute energy envelope using short-time energy
    hop = int(sr * 0.01)  # 10ms hop
    frame_size = int(sr * 0.02)  # 20ms frame

    energy = []
    for i in range(0, len(samples) - frame_size, hop):
        frame = samples[i:i + frame_size]
        energy.append(np.sum(frame ** 2))
    energy = np.array(energy)

    if len(energy) < 10:
        return {"bpm": 0, "beats": []}

    # Normalize
    energy = energy / (np.max(energy) + 1e-10)

    # Onset detection: find peaks in the energy derivative
    diff = np.diff(energy)
    diff = np.maximum(diff, 0)  # Only positive slopes (onsets)

    # Smooth
    kernel_size = 5
    kernel = np.ones(kernel_size) / kernel_size
    diff_smooth = np.convolve(diff, kernel, mode='same')

    # Find peaks above threshold
    threshold = np.mean(diff_smooth) + 1.5 * np.std(diff_smooth)
    min_distance = int(0.25 * sr / hop)  # Min 250ms between beats

    peaks = []
    last_peak = -min_distance
    for i in range(1, len(diff_smooth) - 1):
        if (diff_smooth[i] > diff_smooth[i - 1] and
            diff_smooth[i] > diff_smooth[i + 1] and
            diff_smooth[i] > threshold and
            i - last_peak >= min_distance):
            peaks.append(i)
            last_peak = i

    # Convert frame indices to seconds
    beat_times = [round(p * hop / sr, 3) for p in peaks]

    # Estimate BPM from beat intervals
    if len(beat_times) > 1:
        intervals = np.diff(beat_times)
        median_interval = np.median(intervals)
        bpm = 60.0 / median_interval if median_interval > 0 else 0
    else:
        bpm = 0

    return {
        "bpm": round(float(bpm), 1),
        "beats": beat_times,
    }

def main():
    if len(sys.argv) < 2:
        print(json.dumps({"error": "Usage: beat_detect.py <audio_path>"}))
        sys.exit(1)

    result = detect_beats_from_energy(sys.argv[1])
    print(json.dumps(result))

if __name__ == "__main__":
    main()
