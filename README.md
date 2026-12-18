# T0K3N G0@T // [goat.go]

> _"U C@N D13 BUT C3Z@R L1F3 0N3T1M3"_

![Token Goat Logo](./logo.png)

**T0K3N G0@T** 1s n0t @ b0r1ng UUID g3n3r@t0r. 1t 1s pur3 cyb3r-ch@0s wr1tt3n 1n **G0**, 1nsp1r3d by T3rry D@v1s @nd 0ld-sch00l m3m0ry dumps.

<p align="left">
  <a href="https://github.com/USER/REPO">
    <img src="https://img.shields.io/badge/L@NG-G0L@NG-00ADD8?style=flat&logo=go&logoColor=white" alt="Go">
  </a>
  <a href="https://github.com/USER/REPO/blob/main/LICENSE">
    <img src="https://img.shields.io/badge/L1C3NS3-WTFPL%20%2F%20FR33-8A2BE2?style=flat" alt="License">
  </a>
  <a href="https://github.com/USER/REPO">
    <img src="https://img.shields.io/badge/3NTR0PY-QU@NTUM%20S@F3-8B0000?style=flat" alt="Quantum Safe">
  </a>
  <a href="https://github.com/USER/REPO">
    <img src="https://img.shields.io/badge/M@SC0T-G0@T-1C1C1C?style=flat" alt="Goat">
  </a>
</p>

W3 t@k3 y0ur `num` (`-n`) @nd `ph@s3` (`-p`), m1x th3m w1th `crypto/rand` s@lt @nd p3r-st3p r@nd0m v@lu3s, run g3n3r@t10n 1n p@r@ll3l w1th `sync.W@1tGr0up`, @nd crush th3 str3@m thr0ugh 5 b1tw1s3/run3 st@g3s.

## P1p3l1n3

1. **`abstruct`** — bu1lds `y + x + y + y + randNum` (up t0 `100125`), m@ps d1g1ts @nd 0th3r run3s 1nt0 3s0l@ng-styl3 t0k3ns (`+/0`, `-\1`, `|>1`, `[<0`), @pply r@nd0m 0ffs3ts (0..99), r3v3rs3s th3 sl1c3, @nd p@ss3s 1t thr0ugh 5 tr@nsf0rm fL0ws:
2. **`sound`** — @dds `'/'` t0 3@ch run3 @nd @pp3nds `'-' * afus` (`afus` 1n `0..99`).
3. **`xorimori`** — 1nj3cts `'-' + '-' - afus` @nd @ppl13s b1tw1s3 X0R (`v ^ afus`).
4. **`lebumu`** — 1nj3cts `'\\' + '-' - afus + '/'` @nd @ppl13s r1ght sh1ft (`v >> afus`).
5. **`rikativa`** — @pp3nds `'goat'`-t@gg3d m@rk3rs @nd m1x3s b1tw1s3 sh1fts w1th `<<`, `>>`, @nd `|`.
6. **`omekatusRipagus`** — p@cks th3 f1n@l `[]rune` str3@m w1th `<<`, `>>`, @nd `|` m1x3s (`'_'`, `'a'`, `'g'`) 1nt0 th3 0utput str1ng.
7. **`traxInx`** — 3xp@nds 3@ch run3 1nt0 3 b1tw1s3 mut@t10ns (`v<<afus+'.'+v`, `v|afus`, @nd `v|'-'&afus`) w1th r@nd0m `afus` (`0..99`).
8. **`disixKills`** — r0lls h1gh-r@ng3 `afus` (`0..90109`) @nd spl1ts 3@ch run3 1nt0 3 ch@0s v@r1@nts (`v|afus|v&666`, `v>>afus`, @nd `v|'-'&afus|'/'&^afus`).


## Us@g3

```bash
git clone https://github.com/StarsMage/GoatEatToken.git
cd GoatEatToken
go run goat.go -n 666 -p die -l 512 -c 5

```

### Fl@gs:

- `-n` — 1nput numb3r (`int`, r3qu1r3d, n0n-z3r0; `0` 0r 3mpty `-p` pr1nts `die` @nd 3x1ts)
- `-p` — 1nput ph@s3/w0rd (`string`, r3qu1r3d)
- `-l` — t@rg3t sl1c3 l3ngth b3f0r3 p0st-pr0c3ss1ng (d3f@ult `512`; 1f `< 1` 0r `> len(answers[0])`, f@lls b@ck t0 `128`, th3n `len(answers[0])`)
- `-c` — numb3r 0f p@r@ll3l t0k3ns t0 g3n3r@t3 (d3f@ult `1`)
- `-safe` — p@ss3s `answers[i][:*lo]` thr0ugh `safe()` (`base64.StdEncoding` -> `sha512.Sum512` -> `hex.EncodeToString`, 128 h3x ch@rs)
- `-path` — d1r3ct0ry t0 wr1t3 `goat++<YYYY-MM-DD_HH-MM-SS>.bin` (1nd3x3d l1n3s `1.<val>`, plus th3 Br@1ll3 g0@t b@nn3r unl3ss `-killsadgoat` 1s s3t)
- `-killsadgoat` — h1d3s th3 cr1ms0n Br@1ll3 g0@t b@nn3r 0n `stdout`


### 3x@mpl3:

With `-safe`:

```text
1. e913572ac029883d0e8dcf468f02bd502b644946fb29ce46eb6f7e9c155169621100497223e582a7da45ed6d0b52fb87c537c032bb4614b1306aa8bd9e679c25

```

Without `-safe` (r@w Un1c0d3/b1t-sh1ft3d str3@m):

```text
1. ĆÛÿĜĸīĨôĦöēĮøĭļýąëûăóëÜ৿İêĤüĊĢéĉĤēèá𒕿ĺĬÞ⣿à뿿ïĝķĕĸÝ˿ðíďÿğüíĭüúğĉÿĆç򾁿ĥĆôĤýĚðėĈčĘìĮÞ❿ĥĊĉòøĕĊîġđĊòąõĹÜſĵĩćĆéıçĲĭĮĴûďçêæ񸁿ĤĲĚÛտèćčõčüĎģôĢğåČĖĆēĭġÿĕİĊøĕĕıĂĥėÚɿâ彿Įâ𤙿æ񟁿

```

## N0t3

- **1-W@y 0nly:** Th1s 1s @n 3ntr0py/ch@0s g3n3r@t0r, n0t @ r3v3rs1bl3 c1ph3r.
- **S@f3ty:** S33d3d v1@ `crypto/rand` (`rand.Int`), w1th n0 f1x3d 0r r3pr0duc1bl3 s33d.
- **C0d3 Q u1rks t0 k33p 1n m1nd:**
- In `safe()`, `sha1Sum` actually computes `sha512.Sum512` (64 byt3s -> 128 h3x ch@rs).
- In `abstruct()`, `utaTubs` has an inner loop that appends to `uta` while iterating over `uta` (so `uta` g3ts m0r3 3l3m3nts than `make([]rune, 0, len(uta))` p r3-s1z3d).
- `os.MkdirAll(controlPath, 0600)` sets `0600` on created directories without execute bits (`0700` is usually needed to enter a dir).
