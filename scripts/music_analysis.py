#!/usr/bin/env python3
"""Analyze musical structure: beats, drops, buildups, sections.
Uses librosa for proper musical feature extraction.

Usage: python3 music_analysis.py <audio_path>
Output: JSON with full musical structure.
"""
import sys
import json
import numpy as np
import librosa


def detect_drops(y, sr, onset_env, beats_frames, hop_length):
    """Detect drops: spectral flux spikes preceded by low-energy buildup."""
    # Compute RMS energy in short windows
    rms = librosa.feature.rms(y=y, frame_length=2048, hop_length=hop_length)[0]
    rms_norm = rms / (np.max(rms) + 1e-10)

    # Compute spectral flux (frame-to-frame spectral change)
    S = np.abs(librosa.stft(y, hop_length=hop_length))
    flux = np.sqrt(np.sum(np.diff(S, axis=1) ** 2, axis=0))
    flux = np.concatenate([[0], flux])
    flux_norm = flux / (np.max(flux) + 1e-10)

    # Smooth energy to find broad low/high regions
    kernel_size = int(2.0 * sr / hop_length)  # 2-second smoothing
    if kernel_size < 1:
        kernel_size = 1
    kernel = np.ones(kernel_size) / kernel_size
    energy_smooth = np.convolve(rms_norm, kernel, mode="same")

    median_energy = np.median(energy_smooth)

    # Find drop candidates: flux spike where energy jumps from below to above median
    min_drop_gap = int(4.0 * sr / hop_length)  # min 4 seconds between drops
    flux_threshold = np.mean(flux_norm) + 2.0 * np.std(flux_norm)

    drops = []
    last_drop_frame = -min_drop_gap

    for i in range(kernel_size, len(flux_norm) - 1):
        if i - last_drop_frame < min_drop_gap:
            continue

        # Check: flux spike
        if flux_norm[i] < flux_threshold:
            continue

        # Check: energy before this point was low (buildup), energy after is high (drop)
        lookback = max(0, i - kernel_size)
        lookahead = min(len(energy_smooth), i + kernel_size // 2)
        energy_before = np.mean(energy_smooth[lookback:i])
        energy_after = np.mean(energy_smooth[i:lookahead])

        if energy_before < median_energy and energy_after > median_energy:
            drop_time = librosa.frames_to_time(i, sr=sr, hop_length=hop_length)
            intensity = float(flux_norm[i])

            # Find buildup start: walk back to find where energy started being low
            buildup_start_frame = lookback
            for j in range(i - 1, lookback, -1):
                if energy_smooth[j] > median_energy:
                    buildup_start_frame = j
                    break
            buildup_start = librosa.frames_to_time(
                buildup_start_frame, sr=sr, hop_length=hop_length
            )

            drops.append(
                {
                    "time": round(float(drop_time), 3),
                    "intensity": round(intensity, 3),
                    "buildup_start": round(float(buildup_start), 3),
                }
            )
            last_drop_frame = i

    return drops


def detect_sections(y, sr, hop_length):
    """Detect structural sections using recurrence matrix + clustering."""
    # Compute chroma and MFCCs for structural similarity
    chroma = librosa.feature.chroma_cqt(y=y, sr=sr, hop_length=hop_length)
    mfcc = librosa.feature.mfcc(y=y, sr=sr, hop_length=hop_length, n_mfcc=13)

    # Stack features
    features = np.vstack([chroma, mfcc])

    # Beat-synchronize features for cleaner segmentation
    rms = librosa.feature.rms(y=y, frame_length=2048, hop_length=hop_length)[0]

    # Use recurrence matrix for structural segmentation
    try:
        R = librosa.segment.recurrence_matrix(
            features, width=3, mode="affinity", sym=True
        )
        # Laplacian segmentation
        n_segments = min(8, max(2, int(librosa.get_duration(y=y, sr=sr) / 15)))
        bounds = librosa.segment.agglomerative(features, n_segments)
        bound_times = librosa.frames_to_time(bounds, sr=sr, hop_length=hop_length)
    except Exception:
        # Fallback: evenly spaced sections
        duration = librosa.get_duration(y=y, sr=sr)
        n_segments = max(2, int(duration / 20))
        bound_times = np.linspace(0, duration, n_segments + 1)

    # Classify each section by energy level
    sections = []
    rms_times = librosa.frames_to_time(np.arange(len(rms)), sr=sr, hop_length=hop_length)
    median_rms = np.median(rms)

    for i in range(len(bound_times) - 1):
        start = bound_times[i]
        end = bound_times[i + 1] if i + 1 < len(bound_times) else librosa.get_duration(y=y, sr=sr)

        # Average energy in this section
        mask = (rms_times >= start) & (rms_times < end)
        if np.any(mask):
            section_energy = float(np.mean(rms[mask]))
        else:
            section_energy = 0.0

        # Classify by energy relative to median
        normalized_energy = section_energy / (np.max(rms) + 1e-10)
        if normalized_energy < 0.3:
            section_type = "intro" if i == 0 else "breakdown"
        elif normalized_energy < 0.6:
            section_type = "verse"
        elif normalized_energy < 0.8:
            section_type = "buildup"
        else:
            section_type = "drop"

        sections.append(
            {
                "start": round(float(start), 3),
                "end": round(float(end), 3),
                "type": section_type,
                "energy": round(normalized_energy, 3),
            }
        )

    return sections


def analyze_music(audio_path):
    """Full musical structure analysis."""
    # Load audio (librosa handles format conversion)
    y, sr = librosa.load(audio_path, sr=22050, mono=True)
    duration = librosa.get_duration(y=y, sr=sr)
    hop_length = 512

    # Beat tracking
    tempo, beat_frames = librosa.beat.beat_track(y=y, sr=sr, hop_length=hop_length)
    # Handle both scalar and array tempo returns
    bpm = float(tempo) if np.isscalar(tempo) else float(tempo[0])
    beat_times = librosa.frames_to_time(beat_frames, sr=sr, hop_length=hop_length)

    # Estimate time signature (simple: check if beats group in 3s or 4s)
    # Default to 4/4
    time_sig = 4
    if len(beat_times) > 8:
        intervals = np.diff(beat_times)
        if len(intervals) > 0:
            median_interval = np.median(intervals)
            # Check for waltz-like grouping (3/4)
            onset_env = librosa.onset.onset_strength(y=y, sr=sr, hop_length=hop_length)
            # Simple heuristic: if every 3rd beat is stronger, it's 3/4
            if len(beat_frames) > 6:
                strengths_3 = [onset_env[min(f, len(onset_env) - 1)] for f in beat_frames[::3]]
                strengths_4 = [onset_env[min(f, len(onset_env) - 1)] for f in beat_frames[::4]]
                if np.mean(strengths_3) > np.mean(strengths_4) * 1.2:
                    time_sig = 3

    # Downbeats (every Nth beat)
    downbeat_times = beat_times[::time_sig].tolist()

    # Onset envelope for drop detection
    onset_env = librosa.onset.onset_strength(y=y, sr=sr, hop_length=hop_length)

    # Detect drops
    drops = detect_drops(y, sr, onset_env, beat_frames, hop_length)

    # Derive buildups from drops
    buildups = []
    for drop in drops:
        buildups.append(
            {
                "start": round(drop["buildup_start"], 3),
                "end": round(drop["time"], 3),
            }
        )

    # Detect sections
    sections = detect_sections(y, sr, hop_length)

    return {
        "bpm": round(bpm, 1),
        "time_signature": time_sig,
        "beats": [round(float(t), 3) for t in beat_times],
        "downbeats": [round(float(t), 3) for t in downbeat_times],
        "drops": drops,
        "buildups": buildups,
        "sections": sections,
        "duration": round(float(duration), 3),
    }


def main():
    if len(sys.argv) < 2:
        print(json.dumps({"error": "Usage: music_analysis.py <audio_path>"}))
        sys.exit(1)

    result = analyze_music(sys.argv[1])
    print(json.dumps(result))


if __name__ == "__main__":
    main()
