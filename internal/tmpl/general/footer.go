package tmpl

import "html/template"

func Footer() template.HTML {
	return template.HTML(`
	<footer class="footer">
		<p>For Call of Cthulhu 7th edition</p>
		<a class="link" target="_blank" rel="noreferrer" href="https://github.com/ropfoo/gothulhu">GitHub</a>
	</footer>
	`)
}
