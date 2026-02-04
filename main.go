package main

import (
	"log"
	"os"
	"strconv"

	"context"
	"fmt"

	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type Post struct {
	Id        int
	Title     string
	Post_text string
}

func ServerStart() {
	fmt.Println("Starting server at port 8000")
	err := http.ListenAndServe(":8000", nil)
	if err != nil {
		fmt.Println("Error starting the server:", err)
	}
}

func main() {
	godotenv.Load()

	conn, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to create connection pool: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hello, Go!")
	})

	http.HandleFunc("/AddPost", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			var post_to_be_added Post
			/* r.ParseForm()
			name := r.FormValue("name")
			fmt.Fprintf(w, "Hello, %s!", name) */
			r.ParseForm()
			post_to_be_added.Id, _ = strconv.Atoi(r.FormValue("id"))
			post_to_be_added.Title = r.FormValue("title")
			post_to_be_added.Post_text = r.FormValue("post_text")
			conn.Query(context.Background(), "insert into posts (id,title,post_text) values ($1,$2,$3)", post_to_be_added.Id, post_to_be_added.Title, post_to_be_added.Post_text)

		} else {
			http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		}

	})

	http.HandleFunc("/posts", func(w http.ResponseWriter, r *http.Request) {
		rows, _ := conn.Query(context.Background(), "select id,title,post_text from posts")
		posts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Post])
		if err != nil {
			log.Fatal(err)
		}

		for _, post := range posts {
			fmt.Fprint(w, post)
		}
	})
	ServerStart()
}
