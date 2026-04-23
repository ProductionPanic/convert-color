# convert-color

Small Go CLI to convert colors between:

- `hex` (`#RRGGBB`, `RRGGBB`, `#RGB`, `RGB`)
- `rgb(r, g, b)` with each channel in `0..255`
- `hsl(h, s%, l%)` with `h` in degrees and `s/l` in `0..100%`
- normalized GLSL `vec3(r, g, b)` with each channel in `0..1`

If `-from` is omitted, the tool auto-detects input format.

## Build

```bash
go build -o convert-color .
```

## Usage

```bash
./convert-color [-from format|-f format] -to format|-t format [-precision n|-p n] "<color>"
```

Examples:

```bash
./convert-color -t vec3 "#ff8800"
./convert-color -to hex "rgb(12, 34, 56)"
./convert-color -to rgb "hsl(240, 100%, 50%)"
./convert-color -f vec3 -t hsl -p 8 "vec3(0.2, 0.4, 0.8)"
```

## Notes

- `vec3(...)` is strictly normalized and rejects values outside `0..1`.
- Aliases: `-f` for `-from`, `-t` for `-to`, `-p` for `-precision`.
- Output precision defaults to `6` decimals for `rgb`, `hsl`, and `vec3`.
- Precision range is `0..12`.


