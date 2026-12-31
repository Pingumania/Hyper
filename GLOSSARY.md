# Hyper

A self-hosted tracker for the release dates of movies, series and games. It does not track watch or play progress.

## Items

**Item**:
One movie, series or game, as known from a provider. Anime is not its own kind: it is a movie or series.
_Avoid_: Title, entry, media

**Media type**:
The kind of an Item: movie, series or game.
_Avoid_: Category, kind

**Removed**:
The state of an Item its provider no longer has. A Removed Item is purged from Hyper after a grace period.
_Avoid_: Deleted, gone, orphaned

**Shallow Item**:
An Item known only from a list (search, Discover, related): name, cover, year, Media type and Primary release date. It is fetched in full when first opened or tracked.

**Discover list**:
A provider's upcoming, popular or trending list of one Media type, stored as Shallow Items and refreshed by the worker every 6 hours.
_Avoid_: Feed, chart

**Platform**:
What a game runs on, such as Windows or PlayStation 5. Movies and series have none.
_Avoid_: Console, system, device

## Library

**Track**:
To follow an Item's release dates. A tracked Item is in the user's Library.
_Avoid_: Follow, watch, subscribe

**Library**:
The set of Items one user tracks.
_Avoid_: Watchlist, tracked list

**Collection**:
A user-named, private subset of the user's Library. Adding an Item to a Collection tracks it; untracking an Item removes it from every Collection.
_Avoid_: List, folder, group

**Feed**:
A user's private calendar subscription that holds the Releases of their Library.
_Avoid_: ICS, calendar link, subscription

## Releases

**Release**:
One dated event of an Item: a movie in one country with one release type, a game on one platform in one IGDB region, or one series episode airing. A game Release is a full release (IGDB status Full Release, or none given), so a game only in early access shows TBA.
_Avoid_: Release date (for the event itself), launch, premiere

**Release type**:
How a movie Release reaches people: theatrical (including limited), digital or physical. Premieres and TV airings are not Releases.
_Avoid_: Format, channel

**Date precision**:
How exactly a Release's date is known: day, month, quarter, year or TBA.
_Avoid_: Accuracy, granularity

**Date change**:
A recorded change of a Release's date or Date precision after the Release was first seen, keeping the old and new value. A Release the provider drops is a Date change to no date.
_Avoid_: Delay, reschedule (a change can also move a date earlier)

**Language**:
The language a user sees Item text in, such as names and summaries. It is the instance's default unless the user overrides it.
_Avoid_: Locale, translation

**Region**:
The country a user picks to decide which movie Releases matter to them.
_Avoid_: Country setting, locale

**Time zone**:
The time zone a user lives in. It decides what "today" is and the Local day of episodes.
_Avoid_: Timezone offset, locale

**Air time**:
The assumed moment an episode becomes available, taken from its network's release time or its origin country's broadcast time.
_Avoid_: Airstamp, broadcast time

**Local day**:
The day a Release falls on for a user. For episodes it is the Air time in the user's Time zone; for all other Releases it is the provider's day.
_Avoid_: Adjusted date, shifted date

**Primary release date**:
The date shown for an Item: the earliest Release in the user's Region, else the earliest Release anywhere. For games, the earliest Release on any platform.
_Avoid_: Release date (unqualified)

**Released**:
An Item whose Primary release date has passed. A series is never Released: it shows its next episode or its status instead.
_Avoid_: Out, available
