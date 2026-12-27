# noisedose

How much of a noise limit does your day use? `noisedose` applies seven published limits to the same list of sounds, for one day and for the week. Go library and command line, no dependency, works offline.

Each number in the package comes with the sentence of the official text it was read from, its address and the date it was read: run `noisedose -rules`. The limits are explained, with the full OSHA table, on [HearWorth's safe decibel levels page](https://hearworth.com/safe-decibel-levels/).

## Command line

```sh
go install github.com/hearworth/noisedose/cmd/noisedose@latest
noisedose -days 3 -nrr 25 94:2h 88.5:3h30m
```

```text
RULE                                                     DAY     WEEK (3 d)  AVERAGE
NIOSH recommended limit, 85 dBA                          298.2%  -           89.7 dBA
OSHA and mine permissible limit, 90 dBA                  43.5%   -           84 dBA
OSHA, mine and railroad action level, 85 dBA             158.1%  -           88.3 dBA
WHO leisure listening limit, 80 dBA for 40 hours a week  -       568.1%      87.5 dBA
EPA everyday noise level, 70 dB over 24 hours            3181%   -           85 dBA
British exposure limit, 87 dB                            187.1%  112.3%      89.7 dBA
British upper action value, 85 dB                        296.5%  177.9%      89.7 dBA

Under a protector labeled NRR 25 worn the whole time, OSHA's Appendix B method estimates 70.3 dBA, from 88.3 dBA.
```

100% is the whole limit. The average is the steady level that would use the same share over the time the limit is written for: 8 hours, 24 hours for the EPA level, 40 hours for the WHO one. `-json` prints the same result with every source.

## Library

```go
all, err := noisedose.Assess([]noisedose.Exposure{{LevelDB: 94, Hours: 2}}, 1)
```

`Day` and `Week` take a limit of your own. `UnderProtector` is the Appendix B estimate from a label's NRR.

## What each limit covers

| ID | Limit | Halves the time every | Counts from | Never above |
|---|---|---|---|---|
| `niosh` | NIOSH recommended limit, 85 dBA for 8 hours | 3 dB | 80 dBA | 140 dBA |
| `pel` | OSHA and mine permissible limit, 90 dBA for 8 hours | 5 dB | 90 dBA | 115 dBA |
| `action` | OSHA, mine and railroad action level, 85 dBA for 8 hours | 5 dB | 80 dBA | 115 dBA |
| `who` | WHO leisure listening limit, 80 dBA for 40 hours a week | 3 dB | every level | |
| `epa` | EPA everyday noise level, 70 dB over 24 hours | 3 dB | every level | |
| `gb87` | British exposure limit, 87 dB, day or week | equal energy | every level | |
| `gb85` | British upper action value, 85 dB, day or week | equal energy | every level | |

The British 87 dB limit, unlike the 85 dB action value, takes into account the hearing protectors the employer provides (regulation 4(5) of the 2005 Regulations). The tool compares it with the levels you enter: for that limit, enter the levels at the protected ear.

Railroads alone may allow continuous noise above 115 and up to 120 dB(A) for 5 seconds a day in all (49 CFR 227.105(d)); the result says so when it applies.

## Limits of the tool

- It does not read a dosimeter file, peak or impact noise, or measurement uncertainty.
- It does not say a sound is safe. Under 100% means less time than that rule allows, nothing more.
- A label's NRR is a laboratory figure, not what one person gets.
- It is not a workplace assessment or medical advice.

## Checks

The tests replay reference cases worked out by a separate Python program, and Table G-16 row by row. `go test ./...` runs them.

## License

Code: MIT. The quoted sentences keep their own terms, see [NOTICE.md](NOTICE.md).
