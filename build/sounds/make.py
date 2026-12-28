import os, subprocess, sys, wave
import numpy as np

SR = 44100
rng = np.random.default_rng(11)
here = os.path.dirname(os.path.abspath(__file__))
root = os.path.dirname(os.path.dirname(here))


def t(d):
    return np.arange(int(d * SR)) / SR


def band(x, lo, hi, order=2):
    f = np.fft.rfftfreq(len(x), 1 / SR) + 1e-6
    return np.fft.irfft(np.fft.rfft(x) / np.sqrt((1 + (lo / f) ** (2 * order)) * (1 + (f / hi) ** (2 * order))), len(x))


def noise(d, lo, hi, order=2):
    x = band(rng.standard_normal(int(d * SR)), lo, hi, order)
    return x / np.abs(x).max()


def soft(x, a=.004, r=.02):
    n, m = max(1, int(a * SR)), max(1, int(r * SR))
    x = x.copy()
    x[:n] *= np.sin(np.linspace(0, np.pi / 2, n)) ** 2
    x[-m:] *= np.cos(np.linspace(0, np.pi / 2, m)) ** 2
    return x


def wood(f, d=.16, bright=.35):
    q = t(d)
    x = np.sin(2 * np.pi * f * q) * np.exp(-q * 34) + .45 * np.sin(2 * np.pi * f * 2.76 * q) * np.exp(-q * 70)
    return soft(x + bright * noise(d, 500, 3200) * np.exp(-q * 160), .0025)


def kalimba(f, d=1.3, air=.1):
    q = t(d)
    x = np.sin(2 * np.pi * f * q) * np.exp(-q * 4.4) + .22 * np.sin(2 * np.pi * f * 2 * q) * np.exp(-q * 8) + .1 * np.sin(2 * np.pi * f * 5.4 * q) * np.exp(-q * 26)
    return soft(x + air * noise(d, 400, 2600) * np.exp(-q * 110), .004, .1)


def bubble(a, b, d=.11):
    q = t(d)
    f = a + (b - a) * (q / d) ** .6
    return soft(np.sin(2 * np.pi * np.cumsum(f) / SR) * np.exp(-q * 26), .006)


def brush(d, lo, hi, peak=.4):
    q = np.linspace(0, 1, int(d * SR))
    return noise(d, lo, hi, 1) * np.where(q < peak, np.sin(q / peak * np.pi / 2) ** 2, np.cos((q - peak) / (1 - peak) * np.pi / 2) ** 2)


def squish(d=.24):
    q = t(d)
    f = 210 + 150 * np.sin(2 * np.pi * 7 * q)
    x = noise(d, 220, 1500) * (.55 + .45 * np.sin(2 * np.pi * 31 * q)) * .5 + np.sin(2 * np.pi * np.cumsum(f) / SR) * .4
    return soft(x * np.exp(-q * 9), .02, .06)


def room(x, amount=.2, size=.5, tone=3000):
    n = int(size * SR)
    out = np.zeros((len(x) + n, 2))
    for c in (0, 1):
        ir = band(rng.standard_normal(n), 160, tone, 1) * np.exp(-np.arange(n) / SR * 6 / size)
        ir /= np.sqrt((ir ** 2).sum())
        size2 = len(x) + n
        out[:, c] = np.fft.irfft(np.fft.rfft(x, size2) * np.fft.rfft(ir, size2), size2) * amount
        out[:len(x), c] += x
    return out


def mix(d, *parts):
    out = np.zeros(int(d * SR))
    for at, x, g in parts:
        i = int(at * SR)
        x = x[:len(out) - i]
        out[i:i + len(x)] += x * g
    return out


def level(x, db):
    n = int(.03 * SR)
    p = np.sqrt(np.convolve((x ** 2).mean(axis=1), np.ones(n) / n, 'same').max())
    x = x * 10 ** (db / 20) / p
    top = np.abs(x).max()
    x = x * min(1, .7 / top)
    m = min(len(x), int(.06 * SR))
    x[-m:] *= np.linspace(1, 0, m)[:, None]
    return x


def save(path, x):
    with wave.open(path, 'wb') as w:
        w.setnchannels(2)
        w.setsampwidth(2)
        w.setframerate(SR)
        w.writeframes((np.clip(x, -1, 1) * 32767).astype('<i2').tobytes())


C, D, E, G, A = 523.25, 587.33, 659.25, 783.99, 880.
small = {
    'tap': (room(wood(330), .13, .22), -27),
    'tab': (room(wood(392, .2, .2) + .5 * np.pad(kalimba(784, .2, 0), (0, 0)), .2, .4), -27),
    'on': (room(mix(.3, (0, bubble(340, 520), 1), (.075, bubble(520, 820), .8)), .16, .3), -28),
    'off': (room(mix(.3, (0, bubble(620, 470), .9), (.075, bubble(430, 290), 1)), .16, .3), -28),
    'open': (room(mix(.42, (0, brush(.36, 350, 2400, .55), .5), (.17, kalimba(E / 2, .25, 0), .35)), .22, .4), -31),
    'close': (room(mix(.36, (0, brush(.28, 260, 1500, .25), .5), (.02, kalimba(C / 2, .25, 0), .3)), .2, .35), -31),
    'tick': (room(wood(620, .06, .5), .06, .12), -33),
    'theme': (room(mix(1.4, (0, brush(.6, 300, 2000), .16), (.04, kalimba(C), .5), (.16, kalimba(G), .45), (.3, kalimba(C * 2), .3)), .35, .9), -29),
    'pet': (room(mix(.75, (0, squish(), .8), (.3, bubble(380, 760, .13), .7), (.52, squish(.18), .4)), .14, .3), -26),
    'note': (room(mix(1.1, (0, kalimba(G), .5), (.12, kalimba(C * 2), .42)), .32, .8), -29),
    'error': (room(mix(.9, (0, kalimba(E / 2, .8), .6), (.16, kalimba(C / 2, .7), .6)), .26, .6), -28),
}


def intro():
    d = 3.5
    left = np.zeros(int(d * SR))
    beats = [(.12 + i * .29, squish(.26), .46 - i * .04) for i in range(4)]
    crickets = noise(1.15, 3600, 4700, 3) * np.maximum(0, np.sin(2 * np.pi * 17 * t(1.15))) ** 3 * np.linspace(1, 0, int(1.15 * SR)) ** 1.5
    pulses = [(.52, bubble(560, 700, .09), .3), (.62, bubble(760, 980, .09), .32), (.83, bubble(500, 620, .09), .24), (1.0, bubble(820, 1100, .09), .3)]
    q = t(2.9)
    pad = sum(np.sin(2 * np.pi * f * q + k) * (1 + .3 * np.sin(2 * np.pi * (.4 + k * .13) * q)) for k, f in enumerate((C / 4, G / 4, C / 2, E / 2, D)))
    pad = band(pad, 60, 900, 1) * np.sin(np.pi * np.minimum(q / 2.9, 1)) ** 1.4 / 4
    notes = [(.98, kalimba(C), .55), (1.15, kalimba(G), .5), (1.40, kalimba(E * 2, 1.6), .32), (1.58, kalimba(C * 2, 1.7), .34)]
    land = [(2.36, brush(.46, 400, 2600, .7), .16), (2.80, wood(330), .34), (2.81, kalimba(C, .65, 0), .3)]
    x = mix(d, (0, crickets, .13), (.45, pad, .34), (.8, brush(.95, 260, 2200, .45), .2), *beats, *pulses, *notes, *land)
    return level(room(x + left, .3, .9, 3400), -21)


ff = sys.argv[1]
for name, (x, db) in small.items():
    p = os.path.join(here, name + '.wav')
    x = level(x, db)
    save(p, x)
    subprocess.run([ff, '-y', '-v', 'error', '-i', p, '-ac', '2', '-c:a', 'libopus', '-b:a', '80k', '-map_metadata', '-1', os.path.join(root, 'src', 'sounds', name + '.webm')], check=True)
    os.remove(p)
    f = np.fft.rfftfreq(len(x), 1 / SR)
    s = np.abs(np.fft.rfft(x[:, 0])) ** 2
    print(f'{name:6} {len(x) / SR:.2f}s peak {20 * np.log10(np.abs(x).max()):.1f} dB centre {int((f * s).sum() / s.sum())} Hz above4k {100 * s[f > 4000].sum() / s.sum():.1f}%')
x = intro()
save(os.path.join(root, 'internal', 'app', 'intro.wav'), x)
e = [20 * np.log10(np.sqrt((x[int(i * .25 * SR):int((i + 1) * .25 * SR)] ** 2).mean()) + 1e-6) for i in range(int(len(x) / SR / .25))]
print('intro', round(len(x) / SR, 2), 'peak', round(float(np.abs(x).max()), 2), [round(v) for v in e])
