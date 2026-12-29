# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the golden images in `cmd/screenshot/testdata`, one for each layout.
[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md) says what was chosen, over what and at what cost.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, the shared `ui/theme`; pure hues, black, white and greys only | the same guard; the shared `ui/theme` tests |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Every screen draws exactly as its golden image; no word is cut | `cmd/screenshot/main_test.go`, `tests/fit` |
| I-7 | Nothing is fetched until the reader asks for an article | the shared `ui/atlas/loop` tests |
| I-8 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | the same tests |
| I-9 | Ink that cannot be saved stays on the page and is said to be unsaved | the shared `ui/writing` tests (`TestInkThatCannotBeSaved`) |
| I-10 | A sentence stands unchanged with its source beside it | `cmd/packwhisky` against the sources themselves; `TestAGoodListPasses` in it |
| I-11 | Whatever names another thing names one that is there | `TestBadDataIsRefused` in `internal/infrastructure/packed` |
| I-12 | The sums of the laboratory hold and refuse what cannot be | `TestThin`, `TestProofs`, `TestVolumes` and `TestTogether` in `internal/domain/strength`; `TestHolding` and `TestShare` in `internal/domain/barrels` |
| I-13 | A photograph that is not the one chosen or whose licence does not let it be passed on stops the packing | `TestEachPartFindsItsFault` in `cmd/packwhisky` |
| I-14 | A drawing of a still carries no measure, heat, time or strength; the pages of distilling have no chart | `TestTheStills`, `TestTheSteps` and `TestNoChartOfAStill` in `internal/application` |
| I-15 | What the reader writes down is kept until the reader deletes it; what cannot be saved stays on the page and is said to be unsaved | the shared `application/diary` tests (`TestDeleting`, `TestASaveThatFails`); `TestEntriesAfterARestart` in the shared `infrastructure/records` |
| I-16 | No page of the reader's own counts what was drunk, sets a target or reminds; how full a bottle is stands nowhere | `TestMyWhiskyCountsNothing`, `TestTheShelf` in `internal/application` |
| I-17 | A tap that changes an entry changes it as it is now, not as it was when the page was drawn | `TestTheWordsOfANote` in `internal/application` |
| I-18 | Pages may be drawn at the same time: no drawing keeps anything between two of them | `TestPagesAreDrawnAtOnce`, `TestDrawingsAreMadeAtOnce` in `tests/fit` |

## 2. Layers

```
internal/domain/
  barrels                   what studies measured in casks; a cask as a plain cylinder
  strength                  strength by volume, the two proofs, volumes, diluting from printed densities
  trade                     distilleries, the roll of those founded and closed, bottlings, engravings
internal/application        what the app does: Book (the page behind every link and every word it shows), with
                            files for each subject
internal/infrastructure/
  packed                    the data and photographs built in, read and held to itself
internal/ui/
  look                      what the app hands to the shared painters: its size, what About says of its sources
  shot                      one of each kind of screen in both layouts
cmd/inkwhisky               the composition root
cmd/packwhisky              holds the data to its published sources; makes the photographs; the check before a release
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the screens as pictures; holds the golden images
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    what the tests share
tests/fit                   every page in both layouts: nothing cut, every letter drawn, no way that leads nowhere
tests/structural            the shared guards over this tree
tests/speed                 the pages timed, run on the tablet
```

## 3. How it runs

### 3.1 From the sources to the tablet

The lists are kept in `packed/data`. `cmd/packwhisky` holds every sentence in them to its source, at
the version recorded beside it; it makes the photographs and SOURCES.md. The app reads what is built in
once, at its start; `packed.Read` refuses data that points at something InkWhisky does not hold. The outlines of the
countries are the shared module's.

### 3.2 A page is data

InkWhisky draws nothing itself. `application.Book` answers a `leaves.Leaf` for each place in the app: a title,
what stands behind the page, its credit, its blocks for each layout and the ways that lead on. The shared `ui/leaf`
measures the blocks, shares the room between them and draws them. What does not fit, a letter the fonts lack and a
word cut short are all told by the painter, so `tests/fit` can hold every page to its place.

### 3.3 A subject

`application/rooms.go` names the pages that are of no one thing; `book.go` sends a link to the subject it belongs to; `front.go` holds the front
page. The pages of a thing, a list, a moment and a person are those of the
shared `application/compendium`; the files of `application` add the pages that only InkWhisky has, such as `maps.go`,
`bottles.go`, `time.go` and `instruments.go`.

### 3.4 A distillery

A distillery is two records by one name: a thing of the almanac, with its words and photographs; a `trade.Distillery`, with
what can be counted, sorted or put on a map. `State` carries the day it was read. A distillery whose place no source gives has none, so
no map can mark it by mistake.

### 3.5 My whisky

What the reader writes down is a `record.Entry` of the shared module: a sort, a number never given again and its fields. `application/mine.go` says which sorts InkWhisky
keeps, a note, a visit and a bottle, with the fields of each; the shared `application/diary` writes, changes, deletes and copies them. The pages that only InkWhisky has are in
files of their own: `minehome.go`, `mynote.go`, `myvisit.go`, `mybottles.go`, `mymap.go` and `mytogether.go`.

An entry names its distillery as words. Where they are the name of one held here, the page shows what the app knows of it apart from what the reader wrote and the map has a place for it; any other name stands in the list alone.
A tap that changes an entry is a `leaves.Write`. It reads the entry anew before it changes it (`changes` in `mine.go`), since the pen may have written since the page was drawn. One that only leads on is a `leaves.To`, so the
walk through every page changes nothing.

### 3.6 The loop

One goroutine, the shared `ui/atlas/loop`, owns the desk and the screen. A page records the
places on it that answer a tap as it draws them, so what is drawn and what answers cannot
differ. An act on a page is a link to another place, a setting changed or both; no subject has code of its own for a tap.

### 3.7 What is kept

| File | Holds |
|---|---|
| `~/.config/inkwhisky/state.json` | the bookmarks, the order of the notes, the pens as they were last left |
| `~/.config/inkwhisky/instruments.json` | the settings of the instruments and how the lists are sorted |
| `~/.config/inkwhisky/notes/` | one file for each thing written about |
| `~/.config/inkwhisky/journal.json` | the reader's own entries, handwriting included |
| `~/inkwhisky-journal/` | a folder for each day's copy: `entries.json`, `notes.csv`, `visits.csv` and `bottles.csv` |
| `~/.cache/inkwhisky/articles/` | one file an article, with an index |
| `~/.cache/inkwhisky/pictures/` | each picture as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space. Notes that
cannot be read are moved aside and kept.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/cited`, `application/credits` | the words and pictures of others with who made them |
| `domain/dates`, `infrastructure/clock` | the day and the distillery that has its turn on it |
| `domain/almanac`, `infrastructure/compendium`, `application/compendium` | things, moments, people and warnings: held, read, held to their sources and shown; the outlines an app draws |
| `domain/dials` | the settings of an instrument and the sorting of a list |
| `domain/record`, `domain/ink`, `application/diary`, `infrastructure/records` | the reader's own entries: what one holds, its handwriting, its pages, its file and its copies |
| `domain/molecules` | the atoms and bonds of a molecule |
| `application/leaves`, `ui/leaf` | pages as data; the one painter of them; the desk over them |
| `infrastructure/sources`, `photographs`, `answers`, `pace` | holding the data to its sources and making the photographs |
| `application/atlas`, `ui/atlas`, `ui/atlas/loop` | bookmarks, notes, moves, the head and foot of a page, the search, the run loop |
| `ui/reader`, `infrastructure/shelf` | fetching, keeping and showing a Wikipedia article |
| `infrastructure/launch`, `statefile`, `notebooks`, `awake`, `genicon`, `pngfile` | the start, the files kept, staying awake while fetching, the launcher icon, the pictures of the screens |
| `domain/geography`, `domain/countries`, `infrastructure/countries` | the countries of today on a map |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, the menu, About and the licence |
| `testkit`, `testkit/leafkit`, `testkit/atlaskit`, `archtest` | golden images, the walk through every tap, the fake screen, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| A page | data, laid out by one painter | a layout and a painter for each page | each kind of page in two layouts would be two pieces of drawing to keep in step |
| The state of a distillery | working, closed or not known, each with its day | working unless said otherwise | an old page says nothing of today |
| A place that no source gives | listed with no mark | a mark on the nearest town | a mark is a statement |
| The Islands | a customary name, said to be one | a sixth region | the law counts them as Highland |
| The line between Highland and Lowland | straight joins between its named points, called a sketch | a line that looks surveyed | the law follows shores, roads and rivers between them |
| A still | drawn in outline with its parts named | a drawing with figures | nobody shall build one from it |
| Vapour over liquid | the study's own table | a chart | a chart can be read as the strength off a still |
| The angels' share | the cells of the table | values worked out between them | nothing was measured there |
| Two studies | never on one axis | one chart of all | their woods, casks and methods differ |
| The law | its own words with the day it was read | a summary | a summary of a law is a claim about it |
| A bottling | its name and strength as registered | a label or a price | the register is the only free source of them; a price invites a purchase |
| Words for a nose | a list in groups | a wheel | the wheels are not free |
| How a bottle of the reader's is | open, closed or empty, as the reader says | how much is left | a level that falls is a tally of drinking |
| Notes side by side | the words that more than one of them has stand out | a mark for how alike they are | such a figure would be a verdict of the app's |
| The distillery of an entry | by its first letter or written in | one list of all | hundreds of names are too many pages to turn |
| What was paid | the reader's own words | a figure that is added up | a sum invites a valuation |
| The counts on a page | counted from the data | written down | a distillery added would make them wrong |
| What has no photograph | a page laid out without one | an empty box or a picture of something else | a picture of something else is a wrong statement |
| The settings of the instruments | a file of their own | the bookmarks' file | they outlive the app's run, whatever page it was left on |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
