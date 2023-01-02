package log

// Common log labels to encourage consistency in log output

// LabelError is for Go errors `log.NamedError(LabelError, err)`
const LabelError = "Error"

// LabelDuration is for performance logging `log.Duration(LabelDuration, duration)`
const LabelDuration = "Duration"
