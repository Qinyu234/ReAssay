package telemetry

import "net/http"

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(data)
}

func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func Middleware(recorder *Recorder, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		ctx := WithTraceparent(request.Context(), request.Header.Get("traceparent"))
		ctx, span := Start(ctx, recorder, request.Method+" "+request.URL.Path)
		if span.Attributes == nil {
			span.Attributes = make(map[string]string)
		}
		span.Attributes["http.method"] = request.Method
		span.Attributes["http.target"] = request.URL.Path
		writer.Header().Set("traceparent", Traceparent(ctx))
		status := &statusWriter{ResponseWriter: writer}
		next.ServeHTTP(status, request.WithContext(ctx))
		End(ctx, recorder, span, statusName(status.status))
	})
}

func statusName(status int) string {
	if status >= http.StatusInternalServerError {
		return "error"
	}
	return "ok"
}
