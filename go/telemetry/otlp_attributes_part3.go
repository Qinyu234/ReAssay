package telemetry

func _ra30ecd8b5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra30ecd8b5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func stringValue(value string) otlpValue {
	converted := value
	return otlpValue{StringValue: &converted}
}
