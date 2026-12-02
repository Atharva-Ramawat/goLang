package main 
import(
	"log"
	"fmt"
	"net/http"
)
func main{
	http.HandleFunc("/", handler)
	log.Fatal(http.ListenAndServ("localhost:8000", nil))
}
func handler(w http.ResponseWritter, r *http.Request){
	fmt.Fprint(w, "URL.Path = %q\n",r.URL.Path)
}