package igdb

import (
	"fmt"
	"strconv"
	"time"

	"hyper/internal/provider"
)

type releaseDate struct {
	Y          int    `json:"y"`
	M          int    `json:"m"`
	D          int    `json:"d"`
	Human      string `json:"human"`
	DateFormat int    `json:"date_format"`
	Status     int    `json:"status"`
	Platform   int    `json:"platform"`
	Region     int    `json:"release_region"`
}

// IGDB release_date_statuses IDs; 0 means the field is absent.
const (
	statusNone = 0
	statusFull = 6
)

// date builds the calendar date from IGDB's own day fields; imprecise dates use the first day of their period.
func (r releaseDate) date() (string, string) {
	if r.Y == 0 {
		return "", provider.TBA
	}
	// IGDB date_formats IDs: 0 YYYYMMDD, 1 YYYYMM, 2 YYYY, 3-6 YYYYQ1-YYYYQ4, 7 TBD.
	switch f := r.DateFormat; {
	case f == 0:
		if r.D != 0 {
			return fmt.Sprintf("%04d-%02d-%02d", r.Y, r.M, r.D), provider.Day
		}
		// Recorded day-format releases carry y and m but no d; the day is only in human, e.g. "May 19, 2015".
		if t, err := time.Parse("Jan 2, 2006", r.Human); err == nil && t.Year() == r.Y && int(t.Month()) == r.M {
			return t.Format(time.DateOnly), provider.Day
		}
		return fmt.Sprintf("%04d-%02d-01", r.Y, r.M), provider.Month
	case f == 1:
		return fmt.Sprintf("%04d-%02d-01", r.Y, r.M), provider.Month
	case f == 2:
		return fmt.Sprintf("%04d-01-01", r.Y), provider.Year
	case f >= 3 && f <= 6:
		return fmt.Sprintf("%04d-%02d-01", r.Y, (f-3)*3+1), provider.Quarter
	}
	return "", provider.TBA
}

// releases keeps full releases only, one per (platform, region): the earliest dated one, else a TBA one.
func releases(rds []releaseDate) []provider.Release {
	var out []provider.Release
	idx := map[[2]string]int{}
	for _, rd := range rds {
		if rd.Status != statusNone && rd.Status != statusFull {
			continue
		}
		date, prec := rd.date()
		rel := provider.Release{Platform: strconv.Itoa(rd.Platform), PlatformName: platformName(rd.Platform), Region: regionName(rd.Region), Date: date, Precision: prec}
		k := [2]string{rel.Platform, rel.Region}
		i, seen := idx[k]
		if !seen {
			idx[k] = len(out)
			out = append(out, rel)
			continue
		}
		if old := out[i]; date != "" && (old.Date == "" || date < old.Date) {
			out[i] = rel
		}
	}
	return out
}

// IGDB release_date_regions IDs.
var regions = map[int]string{
	1: "europe", 2: "north_america", 3: "australia", 4: "new_zealand", 5: "japan",
	6: "china", 7: "asia", 8: "worldwide", 9: "korea", 10: "brazil",
}

func regionName(id int) string {
	if n, ok := regions[id]; ok {
		return n
	}
	return "region " + strconv.Itoa(id)
}

// shortcut: static names for common IGDB platform IDs, since the platforms endpoint is not recorded; fetch names from IGDB once it is.
var platforms = map[int]string{
	3: "Linux", 6: "PC (Microsoft Windows)", 9: "PlayStation 3", 12: "Xbox 360", 14: "Mac",
	34: "Android", 39: "iOS", 41: "Wii U", 48: "PlayStation 4", 49: "Xbox One",
	130: "Nintendo Switch", 167: "PlayStation 5", 169: "Xbox Series X|S", 508: "Nintendo Switch 2",
}

func platformName(id int) string {
	if n, ok := platforms[id]; ok {
		return n
	}
	return "IGDB platform " + strconv.Itoa(id)
}

// countryRegions maps a Region (ISO 3166-1 country) to its IGDB release region; unlisted countries use worldwide.
var countryRegions = map[string]string{
	"US": "north_america", "CA": "north_america",
	"AU": "australia", "NZ": "new_zealand", "JP": "japan", "CN": "china", "KR": "korea", "BR": "brazil",
}

func init() {
	for _, c := range []string{
		"AT", "BE", "BG", "CH", "CY", "CZ", "DE", "DK", "EE", "ES", "FI", "FR", "GB", "GR", "HR", "HU", "IE", "IS",
		"IT", "LI", "LT", "LU", "LV", "MT", "NL", "NO", "PL", "PT", "RO", "SE", "SI", "SK", "UA", "RS", "TR",
	} {
		countryRegions[c] = "europe"
	}
	for _, c := range []string{"HK", "TW", "SG", "MY", "TH", "ID", "PH", "VN", "IN", "MO"} {
		countryRegions[c] = "asia"
	}
}

// Translates is false: IGDB text comes in English only.
func (c *Client) Translates() bool { return false }

// GameRegion is the IGDB release region for a Region country code, or "" when only worldwide Releases apply.
func (c *Client) GameRegion(country string) string { return countryRegions[country] }
