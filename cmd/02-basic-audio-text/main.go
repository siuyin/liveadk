// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package main serves the basic audio-text demo UI.
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/siuyin/dflt"
)

//go:embed web
var webFiles embed.FS

func main() {
	log.SetOutput(os.Stdout)

	port := dflt.EnvString("PORT", "8080")

	staticContent, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatalf("failed to create web sub-filesystem: %v", err)
	}

	fileServer := http.FileServer(http.FS(staticContent))
	http.Handle("/", fileServer)

	fmt.Printf("Serving UI on http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
