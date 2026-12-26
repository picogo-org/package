## Package dependencies and API guidelines

| Importer | Required direct import | Optional imports |
|---|---|---|
| `chip` | `raw` | |
| `toy` | `raw` | `chip` |

- `raw` centralizes SFR definitions and hardware mappings.
- `chip` exposes hardware IP configuration. Its API varies by platform.
- `toy` fully hides hardware details. Aim for at most three parameters per function and use the same parameter ranges for the same API across platforms.
  - Exception: `Line(x1, y1, x2, y2)` and `SetSpritePixel(slot, x, y, color)` take four parameters on all platforms. They are grandfathered exceptions to the three-parameter guideline; do not add further four-parameter functions without a documented reason.

## Font assets

- `pce/toy/press_start_2p.chr` and `snes/toy/press_start_2p.chr` are converted resources derived from the Press Start 2P font.
- Each of `pce/` and `snes/` carries a copy of the font's SIL Open Font License (`OFL.txt`) next to the derived `.chr` asset it covers. The top-level `OFL.txt` is the same license text.
- The rest of this repository is under the MIT License (see `LICENSE`).

