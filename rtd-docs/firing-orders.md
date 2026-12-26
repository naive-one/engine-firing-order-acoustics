# Firing Orders & Crankshaft Harmonic Orders

Primary firing pulse frequency for any four-stroke piston engine is:

```text
f_primary (Hz) = (RPM / 60) * (Cylinders / 2)
```

For a 4-rotor Wankel engine firing once per rotor per eccentric-shaft revolution (`CycleDeg = 360`):

```text
f_rotary (Hz) = (RPM / 60) * 4
```

| Engine | Firing Order | Idle RPM | Redline RPM | Peak Output | Interactive Audio |
| :--- | :--- | :---: | :---: | :---: | :--- |
| 5.0L Cross-Plane V8 | `1-5-4-2-6-3-7-8` | 720 | 7,200 | 465 HP / 565 Nm | [V8 Simulator](https://carenginesimulator.com/v8-engine-simulator) |
| 4.5L Flat-Plane V8 | `1-5-3-7-4-8-2-6` | 950 | 9,000 | 570 HP / 540 Nm | [Flat-Plane V8](https://carenginesimulator.com/v8-engine-simulator) |
| 5.2L NA V10 | `1-6-5-10-2-7-3-8-4-9` | 920 | 8,700 | 610 HP / 560 Nm | [V10 Simulator](https://carenginesimulator.com/v10-engine-simulator) |
| 6.5L NA V12 | `1-7-5-11-3-9-6-12-2-8-4-10` | 900 | 9,200 | 780 HP / 720 Nm | [V12 Simulator](https://carenginesimulator.com/v12-engine-simulator) |
| 2.6L 4-Rotor Wankel | `1-3-2-4 (90°)` | 1,450 | 10,500 | 700 HP / 608 Nm | [Rotary Simulator](https://carenginesimulator.com/rotary-engine-simulator) |
| 2.0L Turbo I4 | `1-3-4-2` | 850 | 7,500 | 380 HP / 480 Nm | [Inline-4 Simulator](https://carenginesimulator.com/inline-4-engine-simulator) |
| 4.0L Flat-6 Boxer | `1-6-2-4-3-5` | 920 | 9,000 | 510 HP / 470 Nm | [Boxer Simulator](https://carenginesimulator.com/boxer-engine-simulator) |
| 6.7L Turbo Diesel I6 | `1-5-3-6-2-4` | 650 | 3,400 | 420 HP / 1,356 Nm | [Diesel Simulator](https://carenginesimulator.com/diesel-engine-simulator) |
| 6.2L Supercharged V8 | `1-8-4-3-6-5-7-2` | 750 | 6,500 | 797 HP / 959 Nm | [Soundboard](https://carenginesimulator.com/car-sound-simulator) |

See the visual [Firing Order & Acoustics Guide](https://carenginesimulator.com/firing-order-guide) on RevDyno for animated exhaust behavior and induction comparisons.
