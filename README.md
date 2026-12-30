# InkWhisky

From grain to glass, for the eInk reMarkable Paper Pro device

![The front page in landscape: the distillery of the day beside the thirteen subjects](docs/inkwhisky-front-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](docs/inkwhisky-front-portrait.png).*

A companion to whisky. It goes from a field of barley to a cask in a dark store: the malting, the stills, the coopers, what
eight years in wood do to a spirit, the laws that say what may be called whisky and a history told plainly. My whisky is for what
you tasted, where you went and what stands on your shelf. What is built in needs no network; a full Wikipedia article is fetched only when you ask for one.

> **Commercial licences available.** InkWhisky is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the words and
> figures of the sources and the photographs keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
wonders how whisky is made, where it comes from and how its distilleries rose and fell. Somebody who never drinks loses nothing: every
page can be read without a glass; a visit or a bottle that was a gift can be written down as well as a taste.

![My whisky in landscape: notes and visits in a list with their days and ratings, beside three bottles on a shelf, two open and one closed](docs/screens/inkwhisky-mine-landscape.png)

*My whisky, with entries made up for the picture.*

## Who it is not for

- An unmodified tablet.
- Anyone who wants to distil: no page gives a measure, a heat, a time or a strength of a still.
- Anyone who wants to choose what to buy: InkWhisky gives no price, no score and no verdict on a distillery or a bottle. The only ratings and prices are those you write down yourself.
- Anyone who wants advice on health or on how much to drink: the app gives none and invites nobody to drink. It adds up nothing you drank.
- Anyone who wants to be told when a cask is ready or how it will taste: its laboratory does arithmetic and foretells nothing.

## What it does

- **World:** 339 distilleries in 23 countries on maps, with Scotland's regions and the line between Highland and Lowland.
- **Distilleries:** each with a page: its founding, its owner, its stills, its water and whether it was working on the day its source was
  read. 108 have a photograph. Two or three can stand side by side. 759 bottlings of one register show the strength on the label.
- **Grain to glass:** 8 steps from the field to the bottle and the world's harvest of ten grains, year by year from 1961 to 2024.
- **Stills:** a pot still and a column still cut open, their parts named, with the spirit safe.
- **Casks:** 16 kinds of cask and ways of using them, how five barrels make four hogsheads and what is in four oaks.
- **Time in wood:** the angels' share by warmth and damp, 31 barrels measured for eight years and the fungus that blackens the walls.
- **Science:** 186 subjects in 14 groups, 62 molecules drawn from their atoms and 15 studies with their tables.
- **Nose and glass:** 93 words for what is smelled, the compounds a review uses them of and the shapes of eight glasses.
- **Kinds and laws:** 34 kinds of whisky and the laws side by side, each with the day it was read.
- **Barnard's round:** 12 engravings from the 1880s, some beside a photograph of our time.
- **History:** 89 dated moments, 25 people and 27 customs. Slavery is told plainly.
- **Laboratory:** diluting, strength and proof, volumes, wood to a litre and a year in the store.
- **My whisky:** your own, by hand or by keys. A note keeps what you saw, smelled and tasted, with words chosen from the 93, its glass, its water and a rating if you want one.
  A visit stands beside what InkWhisky holds of the distillery. A bottle stands on your shelf, open, closed or empty as you say; how much is left is never drawn. A map shows the distilleries you wrote of.
  Set two or three notes, visits or bottles side by side. One button writes a copy of it all on the tablet; it can be brought in again.
- **Distillery of the day** on the front page.
- **Find** any of them by name, then by the words told of it, accents or not.
- **Notes by hand** about any one of them.
- **Read about it** opens the Wikipedia article with its pictures. It needs Wi-Fi
  the first time; after that it is kept on the tablet.
- **Bookmarks** keep a page to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Every page says what stands behind it: Sources, Measured, Worked out, Schematic or Yours. What no source gives is
written "not known" or left out. What you did not write down reads "not written down".

What you write in My whisky is kept until you delete it. InkWhisky does not check it. It does not run while it is closed, so it reminds you of nothing. You write the name of a whisky yourself: a note cannot be begun from one of the 759 bottlings. A copy holds no page of Notes.

What it leaves out: a distillery with no page in Wikipedia has none here, so the list shows who writes for Wikipedia as much as where
whisky is made. Of 106 of the 339 no source says whether they work. The bottlings are those registered for sale in one state of the United
States. The table of the angels' share was measured with rum in Cuba, not with whisky. Each page says so where it matters.

It asks for no account and has no active AI in the software. Nothing you enter leaves the tablet. Nothing leaves it but the
requests for an article you ask to read. Each names the app, its version and
this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Words of every subject | sentences of [Wikipedia](https://en.wikipedia.org), each at a recorded revision; open papers; laws |
| Bottlings | [Iowa Liquor Products](https://data.iowa.gov) of the State of Iowa |
| Harvests | [FAOSTAT](https://www.fao.org/faostat/) of the FAO |
| Oak, casks, air, diluting | open papers under CC BY; two papers of 1908 |
| Densities | Circular 19 of the Bureau of Standards, 1924 |
| Laws | [legislation.gov.uk](https://www.legislation.gov.uk); the European Union; Ireland; the United States; Australia; India; Canada; Taiwan |
| Engravings | Alfred Barnard, The Whisky Distilleries of the United Kingdom, 1887 |
| Molecules | [PubChem](https://pubchem.ncbi.nlm.nih.gov) |
| Maps | [Natural Earth](https://www.naturalearthdata.com/) |
| Photographs | [Wikimedia Commons](https://commons.wikimedia.org). [SOURCES.md](SOURCES.md) names each maker |
| Articles | Wikipedia's MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/InkWhisky/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick InkWhisky and press Install.
4. Open AppLoad on the tablet and start InkWhisky.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/InkWhisky.git
Set-Location InkWhisky
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/InkWhisky.git
cd InkWhisky
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## More screens

- [A note by hand](docs/screens/inkwhisky-mine-note-portrait.png)
- [The words of a note over its glass](docs/screens/inkwhisky-mine-words-landscape.png)
- [The shelf](docs/screens/inkwhisky-mine-shelf-landscape.png)
- [My map](docs/screens/inkwhisky-mine-map-landscape.png)
- [Notes side by side](docs/screens/inkwhisky-mine-side-landscape.png)

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

InkWhisky takes about 54 MB. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Each Wikipedia article you open is kept with its pictures and is not in that figure. The few measured across these apps took 0.5 to 4 MB each. Nothing kept is removed by itself, so it grows as you read. The app does not watch the room left. On a full tablet a new article does not open; nor can what you write be saved. If you mean to read a lot, about 500 MB free is a sensible amount: room for more than a hundred at the larger size.

To clear only the saved articles, open InkFoundry 1.13.0 or later, press More beside the app, then Clear what it saved; the button shows once there is enough to be worth it. Your handwritten notes, My whisky, bookmarks and settings stay. Reading an article again then needs Wi-Fi, since it is fetched afresh.

## Supporting the project

InkWhisky is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to InkWhisky" width="120"></a>

## Licence

© Oliver Ernster. InkWhisky's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The words, the figures and the photographs built in are other people's work and keep their own terms.
So do the `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts.
[NOTICE.md](NOTICE.md) says what each licence covers.
