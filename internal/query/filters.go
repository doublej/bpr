package query

import (
	"strings"
	"time"

	"github.com/doublej/bpr/internal/apperr"
)

// sender normalizes the from: value. "me"/"others" are passed through literally;
// anything else is treated as a user id and resolved to raw by the command layer.
func sender(val string) string {
	switch strings.ToLower(val) {
	case "me":
		return "me"
	case "other", "others":
		return "others"
	}
	return val
}

// mediaTypes maps friendly has: values onto the backend's exact media-type set.
var mediaTypes = map[string]string{
	"media": "any", "any": "any",
	"image": "image", "images": "image",
	"video": "video", "videos": "video",
	"link": "link", "links": "link",
	"file": "file", "files": "file",
}

func (s *Spec) addMedia(val string) error {
	m, ok := mediaTypes[strings.ToLower(val)]
	if !ok {
		return badValue("has", val, "media, image, video, link, file")
	}
	s.Media = append(s.Media, m)
	return nil
}

func (s *Spec) setChatType(val string) error {
	switch strings.ToLower(val) {
	case "group", "groups":
		s.ChatType = "group"
	case "single", "dm", "direct":
		s.ChatType = "single"
	default:
		return badValue("is", val, "group, single")
	}
	return nil
}

func (s *Spec) setDate(dst *time.Time, val string, now time.Time) error {
	t, err := parseDate(val, now)
	if err != nil {
		return err
	}
	*dst = t
	return nil
}

func badValue(key, val, valid string) error {
	return apperr.New(apperr.CategoryUser, "USAGE", "invalid "+key+": "+val).
		WithHint("valid " + key + ": " + valid)
}
