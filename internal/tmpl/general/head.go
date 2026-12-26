package tmpl

import "html/template"

// Stylesheets stay cached for a year, so raise this when changing one
const styleVersion = "2"

type HeadParams struct {
	Title       string
	Description string
	Stylesheets []string
}

func Head(params HeadParams) template.HTML {
	links := ""
	for _, link := range append([]string{"/styling/main.css"}, params.Stylesheets...) {
		links += `<link rel="stylesheet" href="` + link + `?v=` + styleVersion + `">` + "\n"
	}

	return template.HTML(`
	<head>
		<meta charset="UTF-8">
		<meta name="viewport" content="width=device-width, initial-scale=1.0">
		<meta name="description" content="` + params.Description + `">
		<meta name="theme-color" content="#000f10">

		<link rel="icon" type="image/x-icon" href="/favicon.ico">
		<link rel="preload" href="/assets/fonts/im-fell-english.woff2" as="font" type="font/woff2" crossorigin>
		` + links + `
		<title>` + template.HTMLEscapeString(params.Title) + `</title>
	</head>
	`)
}
