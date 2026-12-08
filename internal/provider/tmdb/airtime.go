package tmdb

// airTime is when a series' episodes become available on their TMDB day: an IANA zone and an HH:MM clock.
type airTime struct{ zone, clock string }

// networkAirTimes maps TMDB network IDs to their release time. Each entry is checked against recorded TMDB episode dates
// (testdata/3/network, testdata/3/tv). Disney+, HBO Max, Paramount+, AMC+, ALLBLK, BET+, Peacock (03:00 America/New_York),
// Hulu and Apple TV+ (00:00 America/New_York) join once a series of theirs is recorded.
var networkAirTimes = map[int]airTime{
	213:  {"America/New_York", "03:00"}, // Netflix: Stranger Things
	1024: {"UTC", "00:00"},              // Prime Video: The Boys
}

// countryAirTimes maps origin countries to their capital's or most populous city's zone and an assumed broadcast time,
// checked like networkAirTimes. GB (Europe/London 21:00) joins once a GB series is recorded.
var countryAirTimes = map[string]airTime{
	"US": {"America/New_York", "21:00"}, // ABC Grey's Anatomy, AMC Breaking Bad, HBO
	"JP": {"Asia/Tokyo", "23:00"},       // MBS, NHK G, TOKYO MX Attack on Titan
}

// lookupAirTime uses the first network, then the first origin country; zero means unknown, so episodes stay on TMDB's day.
func lookupAirTime(networks []int, countries []string) airTime {
	if len(networks) > 0 {
		if a, ok := networkAirTimes[networks[0]]; ok {
			return a
		}
	}
	if len(countries) > 0 {
		return countryAirTimes[countries[0]]
	}
	return airTime{}
}
