package main

import "strings"

// Derive maps from the already verified restaurant snapshot. No API call,
// generation, geocoding, new credentials or stored-data migration is needed.
func foodBlogLocation(v *FoodRestaurantInfo) map[string]string {
	if v == nil {
		return nil
	}
	address := strings.TrimSpace(v.RoadAddress)
	if address == "" {
		address = strings.TrimSpace(v.Address)
	}
	name := strings.TrimSpace(v.Name)
	if address == "" || name == "" {
		return nil
	}
	venue := FoodVenue{Name: name, Address: address}
	return map[string]string{"Query": name + " " + address, "Embed": foodMapURL(venue), "Link": foodMapLink(venue)}
}
