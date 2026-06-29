package correlation

import "net/http"

func RegisterRoutes() {

	http.HandleFunc("/correlations", func(w http.ResponseWriter, r *http.Request) {

		switch r.Method {

		case "POST":
			CreateCorrelation(w, r)

		case "GET":
			GetCorrelations(w, r)

		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})
}