package tmdb

// airTime is when a series' episodes become available on their TMDB day: an IANA zone and an HH:MM clock.
type airTime struct{ zone, clock string }

// networkAirTimes holds only release times verified against recorded episode dates in testdata, so other networks wait for a recording.
var networkAirTimes = map[int]airTime{
	213:  {"America/New_York", "03:00"}, // Netflix: Stranger Things
	1024: {"UTC", "00:00"},              // Prime Video: The Boys
}

// countryAirTimes assumes a broadcast time in each origin country's main zone, verified like networkAirTimes.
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
