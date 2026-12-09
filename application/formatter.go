package application

// seperateID disassembled a 14 digits zettel-id-string in a list :[Y,M,D,h,m,s]
func seperateID(timeText string) map[string]string {
	if len(timeText) < 14 {
		return map[string]string{}
	}
	return map[string]string{
		"Y": timeText[0:4],   //Y
		"M": timeText[4:6],   //M
		"D": timeText[6:8],   //D
		"h": timeText[8:10],  //h
		"m": timeText[10:12], //m
		"s": timeText[12:14], //s
	}
}

// Format chooses matching date elements (Y,M,D,h,m,s) aus
func format(timeText string, format string) string { return seperateID(timeText)[format] }

// GetYear returns the year (Y) from the Zettel-ID
func GetYear(timeText string) string {
	return format(timeText, "Y")
}

// GetMonth returns the month (M) from the Zettel-ID
func GetMonth(timeText string) string {
	return format(timeText, "M")
}

// GetTag returns the day (D) from the Zettel-ID
func GetTag(timeText string) string {
	return format(timeText, "D")
}

// GetStunde returns the hour (h) from the Zettel-ID
func GetStunde(timeText string) string {
	return format(timeText, "h")
}

// GetMinute returns the minute (m) from the Zettel-ID
func GetMinute(timeText string) string {
	return format(timeText, "m")
}

// GetSekunde returns the second (s) from the Zettel-ID
func GetSekunde(timeText string) string {
	return format(timeText, "s")
}
