# What each licence covers

InkWhisky's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The data, words and photographs built into it are
separate works by other people. They keep their own terms; the GPL does not replace them.
None of their authors endorses InkWhisky.

The files are in `internal/infrastructure/packed/data`.

## Words

`things.json`, `moments.json` and `people.json` hold whole sentences of Wikipedia's articles, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. The files name each article with the number of the
  revision used; the article's history names who wrote it.
- **Changed here:** marks of reference are left out and loose spaces closed. Nothing else within a sentence is changed.

You may use these files under CC BY-SA 4.0 alone, without the GPL, except for the parts named
below, which keep their own terms. The app names the source beside what it gave.

## Laws

`things.json`, `laws.json` and `asks.json` hold words and figures of laws and standards. The law shown is that of the day it was read.

- **United Kingdom:** the Scotch Whisky Regulations 2009, the assimilated regulation on spirit drinks and the product files of English and of Welsh
  whisky, under the [Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/). Contains
  public sector information licensed under the Open Government Licence v3.0.
- **European Union:** Regulation (EU) 2019/787; reuse allowed with the source named, by Commission Decision 2011/833/EU.
- **Ireland:** Irish Whiskey Act, 1980, under CC BY 4.0 within the Oireachtas (Open Data) PSI Licence.
- **United States:** 27 CFR 5, a work of the government of the United States.
- **Australia:** Excise Act 1901, CC BY 4.0.
- **India:** reproduced as section 52(1)(q) of the Copyright Act 1957 allows.
- **Taiwan:** the text of a law, free of copyright there.
- **Canada:** facts alone. Its words are not shown, since its site's terms allow copying without profit only.

## Warnings

`warnings.json` holds words of the Alcohol and Tobacco Tax and Trade Bureau, a work of the government of the United States; those of the
Foreign, Commonwealth and Development Office are under the Open Government Licence v3.0.

## Distilleries

`distilleries.json` and `roll.json` hold facts that Wikipedia's articles and lists print: founding, owner, stills, water, state. Where a distillery stands is told by
Wikipedia and by Wikidata, whose data is under [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/).

## Bottlings

`bottles.json` holds names, strengths and proofs from [Iowa Liquor Products](https://data.iowa.gov) of the State of Iowa, under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

- **Changed here:** the rows of whisky alone are kept, one for each name with one strength. A name is plain text; no label is shown.

## Harvests

`crops.json` holds figures taken from FAO. FAOSTAT: Production, Crops and livestock products. Licence:
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) with
[FAO's terms for its statistical databases](https://www.fao.org/contact-us/terms/db-terms-of-use/en).

- **Changed here:** the rows of ten grains alone are kept. No figure is changed. FAO does not
  endorse InkWhisky, its views or its use of the figures.

## Measured figures

`measured.json`, `tables.json` and `nose.json` hold figures of open papers as they were printed, under CC BY 4.0; of two papers of 1908 that are out of
copyright in the United States; of Circular 19 of the Bureau of Standards, a work of the government of the United States.
[SOURCES.md](SOURCES.md) names each with its address.

## Molecules

The atoms of `molecules.json` stand where PubChem has them.

## Maps

The outlines of the countries are Natural Earth's, in the public domain, as reMarkablePro-common has them: Crimea is drawn as part of Ukraine.

## Photographs

The folder `photographs` holds pictures from Wikimedia Commons, the twelve engravings of Alfred Barnard's book of 1887 among them, each under its own licence: CC0,
CC BY, CC BY-SA or the public domain. None forbids commercial use or changes.

- **By:** [SOURCES.md](SOURCES.md) names each picture's maker, page and licence; the app
  shows the maker and the licence with the picture.
- **Changed here:** each is made to fit the page; one marked "cropped" there shows a part of the picture.

You may use each under its own licence alone, without the GPL.

InkWhisky is not connected with any of these bodies, nor with any distillery, bottler or trade body; it uses no emblem
or label of theirs.

## Articles

Those a reader opens are Wikipedia's, under CC BY-SA 4.0; each picture has its own
licence, shown with the article. They are fetched, not built in.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.
