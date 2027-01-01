"""Finish spoken lines at a consistent game level. No synthesis or network calls."""
from pathlib import Path
import argparse

import numpy as np
import pyloudnorm as pyln
import soundfile as sf
import soxr

RATE = 44100
LUFS = -22
METER = pyln.Meter(RATE)


def read(path):
    raw, rate = sf.read(path, dtype="float32", always_2d=True)
    mono = raw.mean(axis=1)
    if rate != RATE:
        mono = soxr.resample(mono, rate, RATE, quality="HQ")
    return mono


def level(raw):
    # A meter block is 400 ms. The shortest one-word answers may be shorter.
    padded = np.pad(raw, (0, max(0, RATE // 2 - len(raw))))
    return METER.integrated_loudness(padded)


def finish(raw):
    """Trim only edge silence and preserve unvoiced consonants and breaths."""
    if not np.isfinite(raw).all() or not RATE // 5 < len(raw) <= RATE * 30:
        raise ValueError("Invalid recording length or samples")
    size = RATE // 200
    frames = raw[:len(raw) // size * size].reshape(-1, size)
    power = (frames ** 2).mean(axis=1)
    active = np.flatnonzero(power > max(1e-7, power.max() * 1e-5))
    if len(active) < 15:
        raise ValueError("No audible speech")
    start = int(active[0]) * size - int(.055 * RATE)
    end = (int(active[-1]) + 1) * size + int(.14 * RATE)
    samples = raw[max(start, 0):end].astype(np.float32, copy=True)
    # Keep original attack and tail even on files with no rendered handles.
    n = int(.003 * RATE)
    samples[:n] *= np.linspace(0, 1, n)
    samples[-n:] *= np.linspace(1, 0, n)
    samples = np.pad(samples, (max(0, -start), max(0, end - len(raw))))
    loudness = level(samples)
    if not np.isfinite(loudness) or loudness < -52:
        raise ValueError("Unusable speech level")
    samples *= 10 ** ((LUFS - loudness) / 20)
    # Round only the very highest transients. Leave headroom for Vorbis.
    peak = np.abs(samples)
    hot = peak > .60
    if np.mean(hot) > .01:
        raise ValueError("Excessive peaks, inspect source")
    samples[hot] = np.sign(samples[hot]) * (.60 + .16 * np.tanh((peak[hot] - .60) / .16))
    return samples


def encode(target, pieces):
    """Join complete, level-matched utterances only at intentional pauses."""
    target = Path(target)
    target.parent.mkdir(exist_ok=True, parents=True)
    pause = np.zeros(round(RATE * .105), dtype=np.float32)
    chunks = []
    for part in pieces:
        if chunks:
            chunks.append(pause)
        chunks.append(finish(part))
    audio = np.concatenate(chunks)
    if len(audio) >= RATE * 30:
        raise ValueError(f"Recording too long for playback in {target}")
    tmp = target.with_suffix(".pending")
    sf.write(tmp, audio, RATE, format="OGG", subtype="VORBIS", compression_level=.72)
    decoded, rate = sf.read(tmp, dtype="float32")
    peak = float(np.max(np.abs(decoded)))
    loudness = level(decoded)
    if (rate != RATE or decoded.shape != audio.shape or not 0 < peak < .99
            or not LUFS - 2.5 < loudness < LUFS + 2.5):
        raise ValueError(f"Inspect {tmp} at {loudness:.2f} LUFS and {peak:.2f} peak")
    tmp.replace(target)
    return len(audio) / RATE, loudness, peak


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("target", type=Path, help="output cue.ogg")
    p.add_argument("recordings", nargs="+", type=Path, help="one or more complete utterances")
    args = p.parse_args()
    if args.target.suffix != ".ogg":
        p.error("Choose an .ogg output")
    seconds, loudness, peak = encode(args.target, (read(f) for f in args.recordings))
    print(f"{seconds:.2f} seconds, {loudness:.1f} LUFS, {peak:.3f} peak")


if __name__ == "__main__":
    main()
