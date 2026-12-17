package service

// init registers modern hyphenated Codex session/request headers (plus thread_id)
// in both OpenAI outbound header allowlists without modifying upstream files.
func init() {
	for _, h := range []string{
		"session-id",
		"thread_id",
		"thread-id",
		"x-client-request-id",
	} {
		openaiAllowedHeaders[h] = true
		openaiPassthroughAllowedHeaders[h] = true
	}
}
