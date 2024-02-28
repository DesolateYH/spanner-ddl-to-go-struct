package processor

type field struct {
	SpannerFieldName  string
	SpannerFieldType  string
	GoStructFieldName string
	GoStructType      string
	GoStructTag       string
}
