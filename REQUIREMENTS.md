# InkWhisky: Requirements

Written on 2026-12-29 from the user's plan of the same day. Every page was drawn in both layouts and approved before it was built.

## 1. Introduction

### 1.1 Purpose

From grain to glass, for the reMarkable Paper Pro. It lets the reader go from a map of the world to a distillery, to the grain, the
still and the cask, then to what eight years in wood do to a spirit. It shows how distilleries rose and fell, sets a visitor's
engravings of the 1880s beside the same places as they are now and lays the laws of the countries side by side. A small laboratory
lets the reader work a few sums. Each statement says who makes it. What is built in needs no network; a whole Wikipedia article is
fetched when the reader asks for it.

The app is built round distilleries, not round bottles. Free data on distilleries is good; free data on bottlings is thin.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

Two phases. **Both are in scope.** Each phase ends in a release; work on the next one starts after it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | World, Distilleries, Grain to glass, Stills, Casks, Time in wood, Science, Nose and glass, Kinds and laws, Barnard's round, History, Laboratory (diluting, strength and proof, volumes, wood to a litre, a year in the store); handwritten notes, a distillery of the day |
| 2 | 1.1.0 | My whisky: the reader's own tasting notes, visits and bottles, side by side and on a map; a copy of it all out and in |

Waits, for a later release than 1.0.0:

- Charred beside uncharred: the study of 1908 has one barrel of each, too few for a page of its own.
- The chart of ethanol and water, liquid beside vapour. It must never stand near a still, nor be read as the strength off one.
- More pairs of then and now: a picture of today is held for few of the places whose engraving is.
- Taiwan's law: the text that could be read is that of 2014, which has been changed since.
- The registered file of Irish Whiskey and the changed one of Single Malt Welsh Whisky: neither was read.

Out of scope (decided, not deferred):

- How to distil at home: no page gives a measure, a joint, a heat, a time or a strength of a still.
- Invitations to drink, targets, tallies, streaks, scores of the app's own or reminders. Statements about health, how much to drink or how drunk somebody is.
- What to buy, where to buy it, what it costs, what it is worth; investing or trading. The reader may write down what was paid, in words (FR-096).
- A complete list of the whiskies of the world or of any one distillery.
- Predicting a taste, a quality or a time in the cask from a number.
- Notes on taste written by makers or sellers; the flavour wheels of others.
- Saying that a distillery may be visited.
- Text written or summarised by AI.
- Animation, sound, accounts and telemetry.
- Choosing the layout by hand: it follows the way the tablet is held (FR-008).

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Subject | One part of the app, with a tile of its own on the front page |
| Label | What stands behind what is showing: Sources (words and figures of a named source), Measured (values a named study published), Worked out (the app's own arithmetic), Schematic (a drawing that explains, not to scale) or Yours (what the reader wrote down) |
| Whisky, whiskey | The app writes whisky; it writes whiskey where the maker or the country writes it so |
| Distillery | A place with a page of its own in Wikipedia that makes whisky or has made it |
| State | What the page of a distillery said on the day it was read: working, closed or not known |
| Region | One of three areas a Scottish regulation of 2009 protects: Highland, Lowland, Speyside |
| Locality | One of two smaller areas the same regulation protects: Campbeltown, Islay |
| Islands | A customary name for distilleries on islands other than Islay. In law they are part of Highland |
| The line | The boundary between Highland and Lowland as the regulation describes it |
| Bottling | One name with one strength in the register of liquor products of the state of Iowa |
| Kind | A sort of whisky: by what it is made of, by a word on its label or by its country |
| Moment | One dated event, each with its sort |
| Custom | A way of serving, sharing or keeping whisky that belongs to a people or a place |
| Barnard | Alfred Barnard, who went round the distilleries from 1885 to 1887 |
| Angels' share | What evaporates from a cask |
| US proof | Twice the strength by volume in per cent |
| Old British proof | The measure in use until 1 January 1980, in which 57.15% by volume was 100 degrees |
| Study | One published paper |
| Kept | Stored on the tablet, readable with no network |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- The Scotch Whisky Regulations 2009, S.I. 2009/2890
- Crampton and Tolman, 1908, changes in whiskey stored in wood
- Beverages 2019, 5(4), 60, volume lost from 205 litre barrels
- Iowa Department of Revenue, Iowa Liquor Products
- InkCacao: REQUIREMENTS.md, the nearest app in shape; what it shares with this app comes from the shared code
- Wikipedia: <https://en.wikipedia.org>
- Wikimedia Commons: <https://commons.wikimedia.org>
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002 (colours)

## 2. Overall description

### 2.1 Product perspective

An AppLoad application beside the other eInk apps, sharing their code through the `reMarkablePro-common` module.

### 2.2 User classes

One: the reader. Somebody who never drinks loses nothing: every page can be read without a glass.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi, one 1620 × 2160 qtfb surface in RGB565, taps in
surface pixels and a rotation code on connecting and on every turn. The tablet falls asleep within seconds of the last touch and
every program on it stands still until it wakes; the shared `awake` package holds it awake while a program asks.

The sources, read on a computer on 2026-12-29. Every count was taken from the files by a script.

| Source | What it gives | Counted | What it leaves out |
|---|---|---|---|
| Wikipedia, pages of distilleries | Name, place, founding, state, stills, owner, water, words | 339 distilleries in 23 countries: 174 working, 59 closed, 106 not known. 333 have a position. 108 have a picture | Every distillery with no page of its own. 185 of the 339 are Scottish: the list shows who writes for Wikipedia as much as where whisky is made |
| Wikipedia, list of Scotland | Founding of those that work, closing of those that do not | 166 working, 104 closed | When the closed ones were founded |
| Wikipedia, list of Ireland | The same | 47 working, 22 closed | The same |
| Iowa Liquor Products | Bottlings with their strength | 759 names on 1 December 2026; 460 of them tied to 98 distilleries | All that is not sold through that one state. An age is given only where the name states it |
| Wikipedia, articles | Subjects of science, moments, people, customs, kinds | 186 subjects in 14 groups, 89 moments, 25 people, 27 customs, 34 kinds | |
| Laws and standards | What may be called whisky | 12 texts: 9 laws, 2 protected names and one standard of a trade body, Japan's | Taiwan's newer text; the Irish product file |
| Crampton and Tolman, 1908 | Eight years in 31 barrels | 8 values each year for bourbon and rye | Which barrel stood where; only that most rye lay in heated stores |
| Beverages, 2019 | Volume lost in a year | 21 temperatures by 12 humidities: 252 values | Whisky: the table is of Cuban rum at 40% in 205 litre barrels |
| Ten more open papers, two old tables | Oak, toasting, grain, oxygen, diluting, densities | 23 sets of figures | |
| FAOSTAT | Harvest of ten grains | To 2024 | How much of a harvest goes to whisky |
| Barnard, 1887 | Engravings | 12 | |

Built from the lists: 93 words for what is smelled, in 14 groups. The grouping is the app's own. The one word page drawn names the
review that uses the word.

No free source gives the size of a quarter cask, a barrique, a puncheon, a port pipe, a Madeira drum, a gorda, a blood tub or an octave
as they are used for whisky. No free chart was found that ties a taste to a region.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "InkWhisky"; its folder is
  `/home/root/xovi/exthome/appload/inkwhisky`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a `replace` directive to the sibling folder; a piece a
  second app needs moves there rather than being copied.
- C-6: Clean architecture as in the other apps: ui → application → domain ← infrastructure, held by structural tests; domain and
  application at 100% coverage.
- C-7: All data is built into the application. Commands run by the maintainer make it from named versions of the sources, each checked
  by its SHA-256 or its revision.
- C-8: No data or picture is released until its source's terms allow it to be passed on, commercially as well.
- C-9: Go only: no Python, no C or C++ on the tablet or in the commands.
- C-10: Quantities are held in SI units; the unit is part of the type's name. Strength by volume and strength by weight are two types.
- C-11: "Proof" never stands alone: it is US proof or old British proof, in the types as on the pages.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | The pages of the shared code for World, History, studies and the laboratory serve this app without a change to how the others look | The golden images of the other apps | Before the first page is built |
| A-2 | England's protected name stands as it was read | Reading the register again (FR-065) | Before 1.0.0 is released |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. Within a phase every requirement is needed for that phase's release.

### 3.1 Functional requirements: every subject

**FR-001 Front page** (Must, phase 1)
InkWhisky shall show a front page with one tile for each subject in that release; a tap on a tile opens its subject.
Acceptance: 1.0.0 shows twelve tiles; 1.1.0 shows thirteen, My whisky among them.

**FR-002 Label of a page** (Must, phase 1)
InkWhisky shall show on every page but the front page the word Sources, Measured, Worked out, Schematic or Yours for what is showing.
Acceptance: inspection of the golden images of every subject in both layouts.

**FR-003 Credit** (Must, phase 1)
InkWhisky shall name on every page the source of its figures, words and pictures with their licence. A page about a thing names the
maker of its photograph; a list says that each photograph is credited on its own page.
Acceptance: a test finds the maker of every photograph on the page about its thing.

**FR-004 About these figures** (Must, phase 1)
When the reader taps About these figures in the corner menu, InkWhisky shall show the subject's sources, their versions and licences,
what they leave out and the day they were read.
Acceptance: a test finds every source on the page of each subject that uses it.

**FR-005 Missing value** (Must, phase 1)
If a source has no value for a figure, then InkWhisky shall write "not known" in its place or leave the row out; it shall never write 0.
Acceptance: Kasauli Brewery and Distillery reads "state not known".

**FR-006 Bookmarks** (Must, phase 1)
InkWhisky shall list the bookmarks, the latest first, offer "Keep this page" above them and a cross on each that removes it; a tap on
one shows that page.
Acceptance: a bookmark is there after a restart and shows the same page.

**FR-007 Bookmark not saved** (Must, phase 1; the failure path of FR-006)
If a bookmark cannot be saved, then InkWhisky shall say so on the screen and log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-008 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, InkWhisky shall draw whatever is showing again in the landscape layout for codes 1 and 2 and in the
portrait layout for codes 0 and 3, keeping the choices, the settings of an instrument and an article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of the new layout.

**FR-009 Start on the front page** (Must, phase 1)
When InkWhisky starts, it shall show the front page. When the reader taps a tile, InkWhisky shall show the page that subject opens on.
Until it is closed, the choices made and the settings of each instrument stay as they were left.
Acceptance: set the strength to 43%, go to the front page, open the instrument: it is still 43%.

**FR-010 Corner menu** (Must, phase 1)
InkWhisky shall offer in the shared corner menu, which opens over the page showing: Back, About these figures, About, Licence and Close
InkWhisky.
Acceptance: Close returns to the tablet's interface.

**FR-011 Words shown** (Must, phase 1)
InkWhisky shall describe each thing with whole sentences of its source, unchanged, taken from a revision or a page that is recorded. A
sentence that leans on the one before it stands behind that one or below the name it speaks of.
Acceptance: a test compares every built-in sentence with its recorded source; no sentence flagged as leaning opens a page without a name above it.

**FR-012 Whole article** (Must, phase 1)
When the reader taps "Whole article", InkWhisky shall show the Wikipedia article of what is showing in the shared reader (its credits at
the end) and keep it with its pictures. A page with no such article offers no such button.
Acceptance: Back returns to the same page; the article opens again with the network off.

**FR-013 Article that cannot be had** (Must, phase 1; the failure path of FR-012)
If an article is not kept and cannot be fetched, then InkWhisky shall say on the page whether Wi-Fi is needed, Wikipedia is busy or it
has no such article.
Acceptance: with the network off, the page says that Wi-Fi is needed to read it the first time.

**FR-014 Find** (Must, phase 1)
When the reader enters letters on the shared keys, InkWhisky shall list what matches at the beginning of a word: first those with it in
their name, then those with it in their words, each saying which. Accents count for nothing.
Acceptance: "peat" lists 15 things, the 4 named so first; a sentence with "repeated" is not among them. "feis" lists Fèis Ìle.

**FR-015 Nothing found** (Must, phase 1; the failure path of FR-014)
If nothing matches, then InkWhisky shall say so and keep what was entered.
Acceptance: "zzz" shows the words.

**FR-016 Notes by hand** (Must, phase 1)
When the reader taps Notes on a page about one thing, InkWhisky shall open the shared notebook for it; everything written is listed from
Bookmarks. A page about no one thing offers no Notes.
Acceptance: a note on Talisker is there after a restart; the list of distilleries has no Notes.

**FR-017 Ink that cannot be saved** (Must, phase 1; the failure path of FR-016)
If a note cannot be saved, then InkWhisky shall say so on the notebook's page and keep the ink on the screen.
Acceptance: with the folder read-only, the words are shown and the strokes stay.

**FR-018 Words in English** (Must, phase 1)
InkWhisky shall show everything in English but proper names. A custom may also show its name in its own language.
Acceptance: everything listed has an English name.

**FR-019 Distillery of the day** (Must, phase 1)
InkWhisky shall show on the front page one distillery that has a photograph. It shall be the same one all day, change at midnight by the
tablet's clock and need no network.
Acceptance: the same date gives the same one on every start; none comes twice before each of the 105 that have a photograph and words has come once. It may be one whose state is not known: its page says so.

**FR-020 No picture held** (Must, phase 1)
If no free photograph or drawing of a thing is held, then InkWhisky shall lay the page out without a place for one.
Acceptance: a test finds no empty box on any page.

**FR-021 No way to nowhere** (Must, phase 1)
If a thing has no page, measurement, bottling or article behind a button, then InkWhisky shall show no such button. At either end of a
row of pages or of a map's scales the button that leads no further is grey.
Acceptance: a test finds something behind every black button of every page.

**FR-022 The truth of a picture** (Must, phase 1)
InkWhisky shall say under a photograph what it shows where that is not the thing the page is about.
Acceptance: the coil reads Madagascar, the black walls read Cognac, the green house at Karuizawa reads as the maker's art museum.

**FR-023 Names of places** (Must, phase 1)
InkWhisky shall write whisky, with whiskey where the maker or the country writes it so.
Acceptance: Ireland's page and its kinds read whiskey; a quoted sentence keeps its own spelling.

### 3.2 Phase 1: World

**FR-024 The map of the world** (Must)
World shall open on a map with each country that has a distillery in this book marked and listed with how many; it shall say that these are
the distilleries with a page in Wikipedia, not all there are. A tap on a country opens it; "By name" sorts the list.
Acceptance: the 23 numbers of the list add up to 339.

**FR-025 Scotland and its line** (Must)
InkWhisky shall draw Scotland with its distilleries marked by region in six shapes, its three regions and two localities named as the law
names them and the line between Highland and Lowland through its six named points: Greenock, Cardross railway station, Earl's Seat,
Wallace Monument, Milnathort, Bridge of Earn. It shall say that the straight joins are a sketch.
Acceptance: the page is labelled Schematic; the six names stand beside the six numbers on the same page. The nine distilleries whose
page names no region are not on the count of any.

**FR-026 Closer, wider, by state** (Must)
When the reader taps Closer or Wider, InkWhisky shall draw the map at the next scale; "By state" shall mark working, closed and not known.
"The law" shows the regulation's own words.
Acceptance: at every scale every mark has its key on the same page.

**FR-027 The Islands are a custom** (Must)
InkWhisky shall say wherever it groups distilleries as Islands that this is a customary name and that the law counts them as Highland.
Acceptance: a test finds the words on Scotland, The Islands and every page of the 15 distilleries.

**FR-028 One region** (Must)
InkWhisky shall show for a region or a locality its map with its distilleries numbered, their founding and state in a key, its words and a
photograph; "Sort" changes their order and "Compare" sets some of them side by side.
Acceptance: Islay shows 11.

**FR-029 One country** (Must)
InkWhisky shall show for a country its map with its distilleries numbered and named in a key, its words, "Its kinds" and "Its law".
Acceptance: Japan shows 12, Karuizawa among them as closed; every number on every map has its name on the same page.

**FR-030 No position, no mark** (Must)
If the position of a distillery is not known or is held to be wrong, then InkWhisky shall list it without a mark on any map.
Acceptance: seven are listed and not marked: six with no position and A. Smith Bowman, whose position is wrong in its source.

### 3.3 Phase 1: Distilleries

**FR-031 The distilleries** (Must)
Distilleries shall open on those with a picture, eight to a page, each with its place, founding and state; "Every one" lists all 339,
"By name" and "By place" sort. The page says how many of the whole have a picture.
Acceptance: every one of the 108 with a picture; three buttons lead to all 339, by name of country, by founding and by stills.

**FR-032 One distillery** (Must)
InkWhisky shall show for a distillery its photograph, words, country, region, place, founding, owner, stills and water as far as its source
gives them, its state with the day that was read and ways to its region, its still and its bottlings.
Acceptance: Talisker reads "working, read 8 December 2026"; no capacity is shown, since its source does not date it.

**FR-033 A state not known** (Must; the failure path of FR-032)
If the source does not say whether a distillery works, then InkWhisky shall write "not known" and never "working".
Acceptance: a test finds the 106 so marked on every page that names their state.

**FR-034 A distillery that is gone** (Must)
InkWhisky shall show for a closed distillery a bar of its years with the day it opened and closed where its source gives them.
Acceptance: Dallas Dhu shows 1899, 1983 and 1988.

**FR-035 Sorted by stills** (Must)
InkWhisky shall list the distilleries whose source counts both wash stills and spirit stills with a drawing of a still for each, most first,
"Fewest first" or by founding.
Acceptance: the page says that 145 of 339 have both numbers.

**FR-036 Side by side** (Must)
When the reader chooses two or three distilleries, InkWhisky shall show them side by side: photograph, founding, state, stills, water and
owner. "Change one", "Add one" and "Differences only" change what is shown.
Acceptance: "Differences only" leaves out the state of three that work.

**FR-037 Its bottlings** (Must)
InkWhisky shall list the bottlings of a distillery with their strength, sorted by strength, by name or by age. It shall say that this is what
one American state registers, with the day, that it is not a full list and that a strength may be up to half a per cent out.
Acceptance: Ardbeg shows 19; an age is shown only where the registered name states it; no price is shown anywhere.

**FR-038 Rise and fall** (Must)
InkWhisky shall show for each ten years how many of Scotland's working distilleries were founded and how many of the closed ones closed, above
and below one line of years. It shall say that when the closed ones were founded is not known. "The closed ones" lists them.
Acceptance: the bars add up to 166 and 104.

**FR-039 Ireland: the fall** (Must)
InkWhisky shall show the number of Irish distilleries at the three dates its source gives, with no line drawn between them.
Acceptance: 1,228 in 1779, 246 in 1790, 32 in 1821.

### 3.4 Phase 1: Barnard's round

**FR-040 The engravings** (Must)
InkWhisky shall show the 12 engravings of Barnard's book with the place and what became of it, beside his portrait and where he went.
Acceptance: each engraving reads "working now" or the year it closed; "Alfred Barnard" opens his page, "By place" sorts.

**FR-041 Then and now** (Must)
When the reader taps an engraving, InkWhisky shall show it whole beside a photograph of the same distillery as it is now, each with its date
where known. "Next that still works" goes on to the next.
Acceptance: Bowmore shows both. Neither picture is cropped.

**FR-042 No picture of today** (Must; the failure path of FR-041)
If no photograph of the place as it is now is held, then InkWhisky shall show the engraving alone, larger, with what became of the place.
Acceptance: a closed distillery with no photograph has no empty box.

### 3.5 Phase 1: Grain to glass

**FR-043 Eight steps** (Must)
InkWhisky shall show the way from grain to glass as eight steps, each a picture or a drawing with a tap that opens it; no step gives a
measure, a heat or a time to follow.
Acceptance: eight steps; a test finds no temperature on any of their pages.

**FR-044 One step** (Must)
InkWhisky shall show a step's drawing or photograph, words and ways to the distilleries and machines it names; arrows lead to the step before
and after.
Acceptance: Malting leads to Highland Park.

**FR-045 The grains** (Must)
InkWhisky shall show the grains with the world's harvest of each as a chart, sorted by harvest or by name; it shall say that the harvest is
for every use and that how much goes to whisky is not known.
Acceptance: ten grains for 2024. "Compare" on the page of a grain sets two side by side.

**FR-046 One grain** (Must)
InkWhisky shall show a grain's photograph, words, harvest by year, the three largest growers and the kinds of whisky it goes into.
Acceptance: barley shows 1961 to 2024.

### 3.6 Phase 1: Stills

**FR-047 The stills** (Must)
Stills shall open on the pot still, the column still, the spirit safe, the worm, copper and who has most.
Acceptance: each opens a page of its own.

**FR-048 A still explained** (Must)
InkWhisky shall draw the pot still and the column still cut through, with their parts numbered and named, each fluid told apart by colour and
pattern with its key. The page shall say that it is a drawing to understand, not to build from, of no one maker.
Acceptance: labelled Schematic; no measure, joint, heat, time or strength is on it.

**FR-049 The spirit safe** (Must)
InkWhisky shall show the spirit safe as a photograph and as a drawing with its lock.
Acceptance: the page shows the photograph beside the drawing and leads to Ardbeg.

### 3.7 Phase 1: Casks

**FR-050 The casks** (Must)
InkWhisky shall draw to one scale the casks whose size has a source: the American barrel, the hogshead, the sherry butt and the 700 litres the
law allows. It shall name others without a number and say why.
Acceptance: the drawing of the sizes reads 500 L or 600 L for the butt, since two pages of the source differ; its own page has both as printed.

**FR-051 The cooper** (Must)
InkWhisky shall show a cask with its head, stave, bung hole and hoop numbered and named, the cooper's work and a cooperage.
Acceptance: the head, a stave, the bung hole and a hoop each have a number and a name.

**FR-052 Five barrels make four hogsheads** (Must)
InkWhisky shall show five barrels taken apart and four hogsheads made of them with larger heads, with the sum of both.
Acceptance: 5 × 200 = 1,000 L and 4 × 250 = 1,000 L; it says that the sizes are about.

**FR-053 The oaks** (Must)
InkWhisky shall show the four oaks with a photograph and where each grows; each leads to its page.
Acceptance: a photograph of a leaf never stands for another species.

**FR-054 Used again, finished, sherry, solera** (Must)
InkWhisky shall show a page in words for the second filling, the finish, the sherry cask and the solera. It shall say that a sherry cask
of today is mostly seasoned for the trade.
Acceptance: a finish is never called a whole maturing.

### 3.8 Phase 1: Time in wood

**FR-055 The angels' share** (Must)
InkWhisky shall show the 252 values of the table as printed, each in its cell, in four steps by hue. It shall say on the page that they were
measured with Cuban rum at 40% in barrels of 205 litres.
Acceptance: 20 °C and 60% read 6.25; no value between two cells is worked out anywhere.

**FR-056 Eight years in 31 barrels** (Must)
InkWhisky shall show the averages of 1908 for bourbon and rye as eight small charts, one for each thing measured, each with its own unit. It
shall say that the rye lay mostly in heated stores, so that the chart does not compare two grains.
Acceptance: "The figures" shows every value as printed; the two values for the new rye that the table's own average refutes are left out and named as such.

**FR-057 What is left** (Must)
InkWhisky shall draw how full a barrel was after each of eight years; it shall say that this was read off a printed chart to about one part in
a hundred.
Acceptance: eight barrels for each kind; year 8 reads 65% and 52%.

**FR-058 Black walls** (Must)
InkWhisky shall show the fungus that lives by the vapour with a photograph that says Cognac.
Acceptance: inspection of the golden images.

### 3.9 Phase 1: Kinds and laws

**FR-060 The kinds** (Must)
InkWhisky shall list the 34 kinds in three groups: by what they are made of, by a word on the label, by country.
Acceptance: 11, 7 and 16.

**FR-061 One kind** (Must)
InkWhisky shall show a kind's words, a drawing of what goes into it where the law gives shares, the law it comes from and ways to its places;
"Compare" sets two side by side.
Acceptance: a drawing is held only where a law or a source gives the shares.

**FR-062 Laws side by side** (Must)
InkWhisky shall show for each land the least years, the wood and the largest cask, each from its own law; "Strength", "Grain" and "Words on the
label" show the same lands by another question. It shall name the day the laws were read and say that this is no legal advice.
Acceptance: a law that says nothing reads "not said", never 0; Canada's words are not quoted, since its site's terms bar it.

**FR-063 Japan has a standard** (Must)
InkWhisky shall say that Japan's rule is a voluntary standard of a trade body, not a law; it is not a row of the table.
Acceptance: inspection of the golden images.

**FR-064 The five of Scotland** (Must)
InkWhisky shall show the five categories of the regulations of 2009 as drawings of what is mixed with what; "The law's own words" shows the
passage.
Acceptance: the five names are those of the regulation.

**FR-065 England's name read again** (Must)
Before 1.0.0 is released, the maintainer shall read the register again for English Whisky. It was registered on 1 October 2026 and has been
under appeal since 8 October 2026. While the appeal is open, InkWhisky shall write "name under appeal" beside England.
Acceptance: the release check fails if the day of reading is older than 14 days.

**FR-066 Whisky or whiskey** (Must)
InkWhisky shall show who writes the word which way, in the words of its source.
Acceptance: the button on Kinds and laws opens it.

### 3.10 Phase 1: Nose and glass

**FR-067 Words for a nose** (Must)
InkWhisky shall list 93 words in 14 groups; a group opens on a tap. They are never drawn as a wheel. It says that the grouping is its own.
Acceptance: a test counts the words of each group.

**FR-068 One word** (Must)
InkWhisky shall show for a word the compounds a named review uses it of, each drawn from its atoms. It shall say that this does not prove that a
glass smells of it because of them.
Acceptance: vanilla shows "4 of 5 drawn" and leads back to the sweet words.

**FR-069 The glasses** (Must)
InkWhisky shall draw the glasses to compare their shapes, with their words and no claim that one is best. "Tears on the glass", "The quaich"
and "Water in the glass" open pages in words.
Acceptance: no glass has a score.

### 3.11 Phase 1: Science

**FR-070 The subjects** (Must)
Science shall list 186 subjects in 14 groups with how many each holds; "By name" lists all, "Molecules" shows the compounds.
Acceptance: the 14 numbers add up to 186.

**FR-071 One subject** (Must)
InkWhisky shall show a subject's words, its drawing or photograph where one is held and what it leads to.
Acceptance: every subject opens. Distillation, copper and vapour show words and no chart of strength.

**FR-072 One molecule** (Must)
InkWhisky shall draw a molecule from the atoms and bonds of PubChem, with its formula, its mass and the words a review uses of it.
Acceptance: the atoms drawn equal the formula; "The trans form" shows the other.

**FR-073 Two make less than two** (Must)
InkWhisky shall show that 50 mL of ethanol and 50 mL of water make less than 100 mL, with the chart for every share, worked out from the
densities of 1924; it shall say that the scale does not begin at 0.
Acceptance: 96.47 mL at 20 °C.

**FR-074 The studies** (Must)
InkWhisky shall list the 15 studies and tables; each opens with what was measured, on how many samples, in which unit, with its figures.
Acceptance: "All its figures" shows each value as printed.

**FR-075 One study, one scale** (Must)
InkWhisky shall never put the values of two studies on one axis. Three oaks measured gives each compound a scale of its own and says that bars of
two boxes may not be compared.
Acceptance: guaiacol reads as "no clear difference", as the study marks it. A test finds one study behind each chart.

**FR-076 Methanol and moonshine** (Must)
InkWhisky shall show the two subjects of safety in the words of their sources, with nothing on how a spirit is parted at home.
Acceptance: both are read by hand before release.

### 3.12 Phase 1: History

**FR-077 Through time** (Must)
History shall open on a line of the years with the 89 moments below it in order, each with its date as its source writes it. A mark with no room
beside another is drawn as one with it.
Acceptance: "about" is written where the source writes it; none is called the oldest.

**FR-078 One moment** (Must)
InkWhisky shall show a moment's date, place, words, photograph and what it leads to. A moment that is contested says so and by whom.
Acceptance: 16 moments carry that word.

**FR-079 Slavery told plainly** (Must)
InkWhisky shall tell in the words of its source who was enslaved and what they did, in the moments of Nearest Green and of Mount Vernon, on the
line of years like any other and on the pages of the places. It shall say how thin the proof of a story is.
Acceptance: the page of Nearest Green says that the story may never be proved for certain.

**FR-080 The people** (Must)
InkWhisky shall list the 25 people in the order they lived, with a portrait where a sound one is held. It shall show for each dates, words and moments.
Acceptance: where two sources give two years of birth the page says so; no portrait of doubtful name is shown.

**FR-081 The customs** (Must)
InkWhisky shall show the 27 customs with their country and words, by country or by name; it shall give no recipe and no call to drink.
Acceptance: "By country" sorts; Father Mathew's pledge to drink none is among them.

### 3.13 Phase 1: Laboratory

**FR-085 Every instrument** (Must)
InkWhisky shall list the five instruments and the hydrometer's page. Each instrument shows its settings with their units and limits, its result, a
drawing, what it takes for granted, its source and Start again.
Acceptance: Start again gives the settings of the first start; the hydrometer is a page to read, not an instrument.

**FR-086 Limits of a setting** (Must; the failure path of FR-085)
If the reader asks for a value past a limit, then InkWhisky shall leave the setting at the limit and say on the page why it goes no further.
Acceptance: each of the five shows its own reason, as drawn.

**FR-087 Diluting** (Must)
When the reader sets a volume from 1 to 10,000 mL, its strength from 1 to 100% and a strength wanted, InkWhisky shall show the water to add and the
whole by the plain sum, then what it truly takes, since the two shrink as they meet. It is for a finished whisky.
Acceptance: 100 mL at 60% to 40% give 50 mL and 150 mL by the plain sum; 51.38 mL by the densities. An equal strength gives 0. A strength wanted above the one held is refused.

**FR-088 Strength and proof** (Must)
When the reader sets a strength by volume, in US proof or in old British proof, InkWhisky shall show all three on three scales.
Acceptance: 40% is 80 US proof and 70 old British (69.99, shown to three digits); 210 US proof is refused, since pure alcohol is 200.

**FR-089 Volumes** (Must)
When the reader sets litres, gallons or fluid ounces, InkWhisky shall show the rest, always with US or imperial before the unit.
Acceptance: the word gallon never stands without its country.

**FR-090 Wood to a litre** (Must)
When the reader sets what a cylinder holds, from 1 to 1,000 L, with its height against its width from 1 to 3 or with two lengths, InkWhisky shall
show the wood that touches each litre. It shall say that a cask bulges and that this says nothing about how long a whisky should lie.
Acceptance: 200 L at 1.5 to 1 give 96.3 cm² a litre.

**FR-091 A year in the store** (Must)
When the reader sets a warmth from 10 to 30 °C by ones and a dampness from 40 to 95% by fives, InkWhisky shall show the cell of the table of
FR-055, for one year only. "The whole table" opens FR-055.
Acceptance: labelled Measured; 5 °C is refused, since the table begins at 10 °C; no second year is offered.

### 3.14 Phase 2: My whisky

Each page is drawn in both layouts for the user's approval before it is built. FR-002 to FR-005 and FR-011 to FR-023 hold for each.

**FR-095 A note on a whisky** (Must, phase 2)
When the reader writes down a whisky, InkWhisky shall keep it by hand first, by keys where wanted: name, distillery, strength, what was seen, smelled
and tasted, with the words of FR-067 to choose from and the reader's own beside them, the glass, the water and the day. A rating is given only if wanted. The distillery is chosen by its first letter or
written in.
Acceptance: an entry is there after a restart; an update of the app leaves it as it was; a rating nobody gave is never shown as a low one; writing done after a page was drawn outlasts a tap on it.

**FR-096 A visit and a bottle** (Must, phase 2)
When the reader writes down a visit or a bottle, InkWhisky shall keep it apart from the notes; it shall never count what was drunk. A bottle is closed, open or empty as the reader says; what
was paid for it is free words. The page of a visit shows what InkWhisky holds of the distillery apart from what the reader wrote.
Acceptance: no page shows a total of drinks, a target, a streak or a reminder; none says how much is left in a bottle.

**FR-097 Mine side by side** (Must, phase 2)
When the reader chooses two or three entries, InkWhisky shall show them side by side; what one of them lacks reads "not written down".
Acceptance: a test with an entry that has only a name.

**FR-098 A copy out and in** (Must, phase 2)
When the reader asks for a copy, InkWhisky shall write all entries as JSON and as CSV into one folder on the tablet and name it; when the reader
brings a copy in, InkWhisky shall say what is new and what is already there before it adds anything.
Acceptance: a copy brought in twice adds nothing the second time.

**FR-099 A copy that cannot be read** (Must, phase 2; the failure path of FR-098)
If a copy is not whole or not InkWhisky's, then InkWhisky shall say so, name the place of the fault and change nothing.
Acceptance: a file cut short leaves the entries as they were.

**FR-100 Taking an entry away** (Must, phase 2)
When the reader asks to delete an entry, InkWhisky shall ask first, naming it and what goes with it.
Acceptance: "No" leaves the file as it was.

**FR-101 An entry that cannot be saved** (Must, phase 2; the failure path of FR-095 and FR-096)
If an entry cannot be saved, then InkWhisky shall say so and keep what was entered on the screen.
Acceptance: with the folder read-only, the words are shown.

**FR-102 My map** (Must, phase 2)
When the reader opens My map, InkWhisky shall mark every distillery that a visit or a note of the reader's names, with one shape for a visit, one for a note and one for both; it shall list them beside the map.
Acceptance: a distillery whose place is not known stands in the list with no mark; the numbers on the map are those of the rows beside it.

**FR-103 Yours on a distillery** (Must, phase 2)
When the reader taps Yours on the page of a distillery, InkWhisky shall show all of the reader's notes, visits and bottles that name it. What is begun there has its name already.
Acceptance: a visit begun on the page of Dallas Dhu names Dallas Dhu.

### 3.15 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every page; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-ACCURATE-001 | Every built-in value equals its source's, digit for digit, unit conversions aside | Making the data again, which must give the same files |
| NFR-ACCURATE-002 | Every result of the laboratory agrees with reference values worked out in two ways apart from the app to 1 part in 1,000,000,000 | A table of cases in the domain's tests |
| NFR-COUNT-001 | Every number of things on a page is counted from the data when the page is drawn, never typed | A test that adds one thing to a fake list |
| NFR-DIGITS-001 | No value shows more digits than its source gives; a result shows at most four | A test over every value shown |
| NFR-GEOMETRY-001 | No label and no part of a drawing lies over another by more than the width of a drawn line, unless the data names the pair | The check that draws every page |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; photographs keep their own | A test over the theme |
| NFR-COLOUR-002 | Text on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: a pattern, a shape, a number or a word stands with it | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | Sentences and buttons are at least 34 px, labels, figures of a dense table, notes and credits at least 30 px | A test over the size table |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that it holds every distillery, bottling or kind; that a study's figures are those of whisky in general. Both are said in About.

### 3.16 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol and the marker's device through the shared module.

### 3.17 Data requirements

- **Distilleries:** a stable name, country, region with whether it is law or custom, position where known, founding, state with the day it was
  read, stills, owner, water, words with their source, bottlings.
- **Bottlings:** the name as registered, strength, proof, an age only where the name states it, the day of the register.
- **Subjects, kinds, customs, people, moments, casks, oaks, glasses:** a stable name, words with their source and what each leads to.
- **Laws:** the figures and passages, the law each comes from, its state, the day it was read, whether its words may be quoted.
- **Measurements:** the value as printed, its unit, basis and conditions, its spread where printed, its number of samples, whether it is held back
  and why.
- **Molecules:** the atoms, bonds and places from PubChem, with their number there.
- **Photographs:** each with its maker, its page, its licence and what it truly shows.
- **State kept on the tablet:** bookmarks, notes, the settings of the instruments, the pens as last left and articles; from 1.1.0 the reader's
  own entries. They stay until the reader deletes them; no update removes them and there is no storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Each source keeps its own terms, which NOTICE.md sets out:

| Source | Terms | Used |
|---|---|---|
| Wikipedia | CC BY-SA 4.0 | Sentences and articles, each from a recorded revision; facts of distilleries |
| Laws and registers of the United Kingdom | Open Government Licence v3.0 | Regions, the line, categories, England, Wales |
| Law of the European Union | Reuse allowed with the source named, Decision 2011/833/EU | Facts |
| Irish Whiskey Act, 1980 | CC BY 4.0 within the PSI licence of the Oireachtas | Facts and words |
| Law of the United States | Public domain | Facts and words |
| Law of Australia | CC BY 4.0 | Facts |
| Law of Canada | Free copying for use without profit only | Facts alone, never its sentences |
| Law of India | Copyright Act 1957, section 52(1)(q) | Facts |
| Crampton and Tolman 1908, Dudley 1908 | Out of copyright in the United States | Measurements |
| Circular 19 of the Bureau of Standards, 1924 | A work of the United States government | Densities |
| Twelve open papers, 2015 to 2026 | CC BY 4.0 | Measurements and the words of one review |
| PubChem | Facts of a work of the United States government | Atoms and bonds |
| Iowa Liquor Products | CC BY 4.0 | Bottlings |
| FAOSTAT | CC BY 4.0 with terms of FAO's own (Q-1) | Harvests of grain |
| Barnard's book, 1887 | Public domain | Engravings |
| Wikimedia Commons | Public domain, CC0, CC BY or CC BY-SA, picture by picture | Photographs, each with its maker, its licence and links to both |
| Natural Earth | Public domain | Maps |

A law shown is that of the day it was read; the app says which day.

InkWhisky is not connected with any of them, nor with any distillery, bottler or trade body; it uses no emblem or label of theirs.

### 4.2 Localisation

English only, in British spelling. A quoted sentence keeps its source's spelling. Names in other languages keep their accents.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is a page read as a way to make a spirit: FR-043, FR-048, FR-071 and FR-076 answer it. The
next is a page read as a push to drink: FR-081 and FR-096. The next is a figure of rum taken for whisky: FR-055 and FR-091. The next is a law that has
changed: FR-062 and FR-065.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Amber, copper, antique oak and cream | Pure colours on white | Muted shades read as grey on this panel |
| Thirteen sections with Discover and Settings | Twelve tiles, thirteen with My whisky, on a front page with the distillery of the day; Find, Bookmarks and About these figures from every page | As the other apps |
| Atlas of 8 to 12 countries and 20 to 30 distilleries | 23 countries and 339 distilleries | The free data is wider than was hoped, though not so deep |
| 40 to 60 expressions, each with casks, age, mash and variants | 759 registered names on their distillery's page, with strength alone | No free source gives casks, mash or filtration bottle by bottle |
| Filters by grain, peat, age, cask and strength | Sorting by name, place, founding, stills and state; bottlings by strength, name and age | Most of the filters would search empty fields |
| Coordinates of uncertain places marked apart | Seven distilleries are listed without a mark | A place that is not known is not drawn |
| Capacity with its year | Left out | The source gives it without a year |
| Edges of the regions | The line of Highland and Lowland through its six named points, as a sketch | The law describes it in words; the other edges follow wards of a council, whose shapes were not taken |
| Curves of vapour and liquid | Waits | True as a chart; it may be read as a guide to a still |
| Reflux, cuts and their order | Named in words, with no chart | The same |
| A wheel of flavours | A list in 14 groups | Others' wheels are not free; a list is read more easily on this panel |
| Common casks with ranges of size | Four sizes with a source, the rest named without a number | No free source gives the others for whisky |
| Notes on taste from makers | Left out | They are the makers' own text |
| Pairing with food; links to InkFromage, InkCacao and InkBread | Left out | It would read as a push to drink; none of them has to be there |
| History of each rule | The law as read, with its date | The older texts were not read |
| Original prose | Sentences of the sources, unchanged | No text written by AI |
| Journal in the first run of phases | A release of its own, straight after | The book need not wait for it |
| What a bottle cost | The reader's own words, never added up | A sum invites a valuation |
| Wishlist, favourites | Left out; Bookmarks keep a page | A wishlist invites a purchase |

## Appendix B: Questions that were open

| ID | Question | Who | Answered on 29 December 2026 |
|---|---|---|---|
| Q-1 | FAO's own terms bar the use of its figures "for or in conjunction with the promotion of a commercial enterprise". They were agreed to for the harvests of InkBrew and InkCacao. Do they hold for the harvests of grain here? | The user | Yes, the harvest figures are shown |
| Q-2 | May a bottling carry the maker's product name, as the register writes it? | The user | Yes, as plain text with no label or emblem |
| Q-3 | England's name is under appeal. If it is still open on the day of release, does "name under appeal" suffice? | The user | Yes, with the day it was read, within 14 days of the release |
| Q-4 | Should the distillery of the day pass over those whose state is not known? | The user | No: a photograph and words are enough; the page says "not known" |

## Appendix C: Traceability

| Requirement | The test that fails when it breaks |
|---|---|
| FR-001 | `application`: `TestTheFrontPage`; `cmd/screenshot`: `TestTheScreensMatchTheirGoldens` |
| FR-002 | the golden images of `cmd/screenshot`, each looked at beside its drawing; `tests/fit`: `TestEveryPageFits` |
| FR-003 | `application`: `TestEverySentenceHasItsSource`, `TestEveryPageIsThere`; `cmd/screenshot`: `TestTheScreensMatchTheirGoldens` |
| FR-004 | `application`: `TestEveryPageIsThere`; `tests/fit`: `TestAboutEndsAboveBack` |
| FR-005 | `application`: `TestOneDistillery`; `domain/trade`: `TestWhatIsNotKnown` |
| FR-006 | `application/leaves`: `TestBookmarks` and the `ui/atlas/loop` tests, in reMarkablePro-common |
| FR-007 | `application/leaves`: `TestBookmarks`, in reMarkablePro-common |
| FR-008 | the `ui/atlas/loop` tests, in reMarkablePro-common |
| FR-009 | `application`: `TestASettingStays` |
| FR-010 | `ui/atlas/loop`: `TestTheMenu`, in reMarkablePro-common |
| FR-011 | `cmd/packwhisky`: `TestAGoodListPasses`, `TestEachPartFindsItsFault`; `application`: `TestEverySentenceHasItsSource`; `packed`: `TestAMakerIsAName` |
| FR-012 | `application`: `TestArticlesAndNotes`; the `ui/atlas/loop` and `infrastructure/wikipedia` tests, in reMarkablePro-common |
| FR-013 | `ui/atlas/loop`: `TestArticlesThatDoNotCome`, in reMarkablePro-common |
| FR-014 | `application`: `TestFindsEverySort`, `TestFindLooksInTheWords` |
| FR-015 | `tests/fit`: `TestEveryPageFits`; `ui/atlas/loop`: `TestFinding`, in reMarkablePro-common |
| FR-016 | `application`: `TestArticlesAndNotes`; `ui/atlas/loop`: `TestNotes`, in reMarkablePro-common |
| FR-017 | `ui/writing`: `TestInkThatCannotBeSaved`, in reMarkablePro-common |
| FR-018 | `cmd/packwhisky`: `TestTheFontsHaveEveryLetter`; `application`: `TestFindsEverySort` |
| FR-019 | `application`: `TestTheFrontPage`, `TestTheDayMayHaveAStateNotKnown` |
| FR-020 | `tests/fit`: `TestEveryPageFits`; `application`: `TestThingsWithLittle` |
| FR-021 | `application`: `TestEveryPageIsThere`, `TestNoSuchPage`; `tests/fit`: `TestEveryPageFits` |
| FR-022 | `application`: `TestNamesAndPictures` |
| FR-023 | `application`: `TestNamesAndPictures` |
| FR-024 | `application`: `TestTheMapOfTheWorld` |
| FR-025 | `application`: `TestScotland` |
| FR-026 | `application`: `TestScotland` |
| FR-027 | `application`: `TestScotland` |
| FR-028 | `application`: `TestRegionsAndCountries` |
| FR-029 | `application`: `TestRegionsAndCountries` |
| FR-030 | `application`: `TestNoPositionNoMark`; `domain/trade`: `TestWhatIsNotKnown` |
| FR-031 | `application`: `TestTheLists` |
| FR-032 | `application`: `TestOneDistillery` |
| FR-033 | `application`: `TestOneDistillery` |
| FR-034 | `application`: `TestADistilleryThatIsGone`, `TestALifetimeStaysInItsRoom` |
| FR-035 | `application`: `TestTheLists`; `domain/trade`: `TestLists` |
| FR-036 | `application`: `TestSideBySide` |
| FR-037 | `application`: `TestItsBottlings`; `domain/trade`: `TestShelf` |
| FR-038 | `application`: `TestRiseAndFall`; `domain/trade`: `TestRoll` |
| FR-039 | `application`: `TestRiseAndFall` |
| FR-040 | `application`: `TestBarnardsRound` |
| FR-041 | `application`: `TestBarnardsRound` |
| FR-042 | `application`: `TestBarnardsRound` |
| FR-043 | `application`: `TestTheSteps` |
| FR-044 | `application`: `TestTheSteps` |
| FR-045 | `application`: `TestTheGrains` |
| FR-046 | `application`: `TestTheGrains` |
| FR-047 | `application`: `TestTheStills` |
| FR-048 | `application`: `TestTheStills` |
| FR-049 | `application`: `TestTheStills` |
| FR-050 | `application`: `TestTheCasks` |
| FR-051 | `application`: `TestTheCasks` |
| FR-052 | `application`: `TestTheCasks` |
| FR-053 | `application`: `TestTheCasks`; the golden images of `cmd/screenshot` |
| FR-054 | the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-055 | `application`: `TestTheAngelsShare`; `domain/barrels`: `TestShare` |
| FR-056 | `application`: `TestEightYears` |
| FR-057 | `application`: `TestEightYears` |
| FR-058 | `application`: `TestEightYears`, `TestNamesAndPictures` |
| FR-060 | `application`: `TestTheKinds` |
| FR-061 | `application`: `TestTheKinds` |
| FR-062 | `application`: `TestTheLaws` |
| FR-063 | `application`: `TestTheLaws` |
| FR-064 | `application`: `TestTheLaws` |
| FR-065 | `infrastructure/packed`: `TestTheProtectedNameIsReadBeforeARelease`; `application`: `TestTheLaws` |
| FR-066 | `application`: `TestTheKinds` |
| FR-067 | `application`: `TestTheWords` |
| FR-068 | `application`: `TestTheWords` |
| FR-069 | `application`: `TestTheGlasses` |
| FR-070 | `application`: `TestTheSubjects` |
| FR-071 | `application`: `TestTheSubjects`, `TestNoChartOfAStill` |
| FR-072 | `application`: `TestTheMolecules` |
| FR-073 | `application`: `TestTheStudies`; `domain/strength`: `TestTogether` |
| FR-074 | `application`: `TestTheStudies` |
| FR-075 | the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-076 | `application`: `TestTheWarnings` |
| FR-077 | `application`: `TestThePast` |
| FR-078 | `application`: `TestThePast` |
| FR-079 | `application`: `TestThePast` |
| FR-080 | `application`: `TestThePast` |
| FR-081 | `application`: `TestThePast` |
| FR-085 | `application`: `TestTheInstruments` |
| FR-086 | `application`: `TestTheInstruments` |
| FR-087 | `application`: `TestDiluting`, `TestWaterMakesNothingStronger`; `domain/strength`: `TestThin` |
| FR-088 | `application`: `TestStrengthAndProof`; `domain/strength`: `TestProofs`, `TestAProofPastPureAlcoholIsRefused` |
| FR-089 | `application`: `TestVolumes`; `domain/strength`: `TestVolumes` |
| FR-090 | `application`: `TestWoodToALitre`; `domain/barrels`: `TestHolding` |
| FR-091 | `application`: `TestAYearInTheStore`; `domain/barrels`: `TestShare` |
| FR-095 | `application`: `TestThePageMyWhiskyOpensOn`, `TestANoteIsWrittenDown`, `TestTheWordsOfANote`, `TestMoreWordsThanRoom`, `TestALongNameOverItsPages`, `TestWhichDistillery`; `TestEntriesAfterARestart` in the shared `infrastructure/records` |
| FR-096 | `application`: `TestAVisit`, `TestABottle`, `TestTheShelf`, `TestMyWhiskyCountsNothing` |
| FR-097 | `application`: `TestMineSideBySide`, `TestAGlassKeepsToItsRoom` |
| FR-098 | `application`: `TestACopyOutAndIn`; `TestCopies` in the shared `infrastructure/records` |
| FR-099 | `application`: `TestACopyOutAndIn`; `tests/fit`: `TestThePagesUnderWayFit`; `TestCopiesThatAreBroken` in the shared `infrastructure/records` |
| FR-100 | `application`: `TestDeletingANote`; `TestDeleting` in the shared `application/diary` |
| FR-101 | `application`: `TestWhatCouldNotBeRead`; `tests/fit`: `TestThePagesUnderWayFit`; `TestASaveThatFails` in the shared `application/diary` |
| FR-102 | `application`: `TestMyMap`, `TestACrowdedMap` |
| FR-103 | `application`: `TestYoursOnADistillery` |
