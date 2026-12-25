package service

import (
	"strings"
	"time"
	"unicode/utf16"

	"campus-fellow/server/internal/model"
)

// Match browser/TypeScript string length, including surrogate pairs for emoji.
func length(s string, min, max int) bool {
	n := len(utf16.Encode([]rune(s)))
	return n >= min && n <= max
}
func optionalLength(s *string, max int) bool { return s == nil || length(*s, 0, max) }
func trimPointer(s **string) {
	if *s != nil {
		v := strings.TrimSpace(**s)
		*s = &v
	}
}
func nullEmpty(s **string) {
	trimPointer(s)
	if *s != nil && **s == "" {
		*s = nil
	}
}
func contains(value string, options ...string) bool {
	for _, option := range options {
		if value == option {
			return true
		}
	}
	return false
}

func validateExchange(in *model.ExchangeInput) error {
	in.Title = strings.TrimSpace(in.Title)
	in.Content = strings.TrimSpace(in.Content)
	nullEmpty(&in.ImageURL)
	if err := validateTags(&in.Tags, false); err != nil {
		return err
	}
	if !length(in.Title, 4, 100) {
		return fail(400, "标题应为4—100个字符")
	}
	if !length(in.Content, 10, 10000) {
		return fail(400, "正文应为10—10000个字符")
	}
	if !optionalLength(in.ImageURL, 500) {
		return fail(400, "图片地址过长")
	}
	return nil
}
func validateMate(in *model.MateInput) error {
	in.Title = strings.TrimSpace(in.Title)
	in.Details = strings.TrimSpace(in.Details)
	in.Contact = strings.TrimSpace(in.Contact)
	nullEmpty(&in.ImageURL)
	nullEmpty(&in.Location)
	nullEmpty(&in.Campus)
	nullEmpty(&in.EventStartAt)
	nullEmpty(&in.EventEndAt)
	nullEmpty(&in.Deadline)
	nullEmpty(&in.Notes)
	nullEmpty(&in.TeamNotice)
	if in.Capacity == 0 {
		in.Capacity = 1
	}
	if in.Capacity < 1 || in.Capacity > 20 {
		return fail(400, "招募人数应在1—20人之间")
	}
	if in.Campus != nil && !contains(*in.Campus, "仙林", "鼓楼", "浦口", "苏州", "校外", "线上") {
		return fail(400, "请选择有效的活动地点")
	}
	parseTime := func(raw *string, msg string) (*time.Time, error) {
		if raw == nil {
			return nil, nil
		}
		if t, err := time.Parse(time.RFC3339, *raw); err == nil {
			u := t.UTC()
			return &u, nil
		}
		cst := time.FixedZone("CST", 8*3600)
		if t, err := time.ParseInLocation("2006-01-02T15:04", *raw, cst); err == nil {
			u := t.UTC()
			return &u, nil
		}
		return nil, fail(400, msg)
	}
	startT, err := parseTime(in.EventStartAt, "活动开始时间格式不正确")
	if err != nil {
		return err
	}
	endT, err := parseTime(in.EventEndAt, "活动结束时间格式不正确")
	if err != nil {
		return err
	}
	if startT != nil && endT != nil && !endT.After(*startT) {
		return fail(400, "活动结束时间必须晚于开始时间")
	}
	deadlineT, err := parseTime(in.Deadline, "截止时间格式不正确")
	if err != nil {
		return err
	}
	if deadlineT != nil && endT != nil && deadlineT.After(*endT) {
		return fail(400, "招募截止时间不能晚于活动结束时间")
	}
	if !length(in.Title, 4, 100) || !length(in.Details, 10, 10000) {
		return fail(400, "标题应为4—100个字符，详细说明应为10—10000个字符")
	}
	if err := validateTags(&in.Tags, true); err != nil {
		return err
	}
	if !length(in.Contact, 2, 100) {
		return fail(400, "联系方式应为2—100个字符")
	}
	if !optionalLength(in.ImageURL, 500) || !optionalLength(in.Location, 100) || !optionalLength(in.Notes, 1000) || !optionalLength(in.TeamNotice, 500) {
		return fail(400, "图片地址、地点、备注或集合公告过长")
	}
	return nil
}

func validateTags(tags *[]string, required bool) error {
	if len(*tags) > 6 {
		return fail(400, "最多6个标签")
	}
	clean := []string{}
	seen := map[string]bool{}
	for _, tag := range *tags {
		tag = strings.TrimSpace(tag)
		if !length(tag, 1, 16) {
			return fail(400, "标签应为1—16个字符")
		}
		key := strings.ToLower(tag)
		if !seen[key] {
			clean = append(clean, tag)
			seen[key] = true
		}
	}
	if required && len(clean) == 0 {
		return fail(400, "请填写至少1个标签")
	}
	*tags = clean
	return nil
}
