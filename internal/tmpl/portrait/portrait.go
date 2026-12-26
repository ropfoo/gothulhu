package portrait

import (
	"hash/fnv"
	"html/template"
	"strings"

	"github.com/ropfoo/gothulhu/internal/model"
)

// people from this age on get grey hair
const greyAge = 50

const (
	shade = "#04211f" // clothes, hats and everything in the dark
	skin  = "#c3d8c9"
	dusk  = "#4f8f88" // the side of the face without light
	grey  = "#8fada3"
	cloth = "#0b3b39"
	linen = "#dbe7da"
)

// Portrait draws a photo of the character as an SVG. The same name always
// gets the same face, so a shared character looks the same for everybody.
func Portrait(c model.Character) template.HTML {
	pick := picker(c.Name)

	hair := shade
	if c.Age >= greyAge {
		hair = grey
	}

	var figure string
	if c.Gender == model.Female {
		figure = female(pick, hair)
	} else {
		figure = male(pick, hair)
	}

	return template.HTML(`<svg class="portrait" viewBox="0 0 240 300" preserveAspectRatio="xMidYMid slice" aria-hidden="true">` +
		backdrop(pick(len(tentacles))) + figure + `</svg>`)
}

// picker returns a function that chooses one of n options. The choices only
// depend on the seed and the order of the calls.
func picker(seed string) func(n int) int {
	hash := fnv.New32a()
	hash.Write([]byte(seed))
	state := hash.Sum32()

	return func(n int) int {
		state = state*1664525 + 1013904223
		return int(state>>16) % n
	}
}

// backdrop is the wall behind the person, with something moving on it
func backdrop(kind int) string {
	return `<rect width="240" height="300" fill="#2b8580"/>
	<circle cx="96" cy="112" r="150" fill="#3f9d95"/>
	<circle cx="92" cy="104" r="96" fill="#62b3a8"/>
	<path d="` + tentacles[kind] + `" fill="#1c6864" opacity=".8"/>`
}

func male(pick func(int) int, hair string) string {
	headwear := []string{
		// Fedora
		`<path d="M76 106c-4-44 8-62 28-60 8 1 10 6 17 6s10-6 18-6c20 0 30 20 26 60z" fill="` + shade + `"/>
		<path d="M75 104c28-9 62-9 91 0l-1-13c-28-8-60-8-89 0z" fill="` + dusk + `"/>
		<path d="M40 110c22-16 138-20 162-2-20 14-140 18-162 2z" fill="` + shade + `"/>
		<path d="M82 114c24 6 54 6 77-1l-1 18c-24 8-52 8-75 0z" fill="` + shade + `" opacity=".72"/>`,
		// Flat cap
		`<path d="M72 112c-6-34 18-54 50-54s54 18 48 50c-30-10-66-10-98 4z" fill="` + shade + `"/>
		<path d="M70 112c26-14 66-16 92-6-26 0-60 4-80 16-8 2-14-4-12-10z" fill="` + cloth + `"/>` + eyes(),
		// Side parting
		`<path d="M78 134c-10-50 12-78 46-76 34 0 48 30 38 76-4-20-8-32-14-38-24 6-46 2-56-8-8 10-12 24-14 46z" fill="` + hair + `"/>` + eyes(),
		// Receding hair
		`<path d="M79 138c-8-28-4-48 6-58-2 20 0 34 0 58zM161 138c8-28 4-48-6-58 2 20 0 34 0 58z" fill="` + hair + `"/>` + eyes(),
	}
	beards := []string{
		``,
		// Moustache
		`<path d="M100 164c8-8 16-8 20-4 4-4 12-4 20 4-8 5-14 5-20 2-6 3-12 3-20-2z" fill="` + hair + `"/>`,
		// Full beard
		`<path d="M81 142c2 40 16 62 39 62s37-22 39-62c-6 14-12 18-20 18-6-4-32-4-38 0-8 0-14-4-20-18z" fill="` + hair + `"/>
		<path d="M110 172h20" stroke="` + skin + `" stroke-width="3" stroke-linecap="round"/>`,
	}
	collars := []string{
		// Tie
		`<path d="M114 224h12l5 76h-22z" fill="` + shade + `"/><path d="M112 214h16l-3 13h-10z" fill="` + shade + `"/>`,
		// Bow tie
		`<path d="M120 224l-22-10v20zM120 224l22-10v20z" fill="` + shade + `"/>`,
	}

	top := headwear[pick(len(headwear))]
	beard := beards[pick(len(beards))]

	return `<path d="M94 200h52v34H94z" fill="` + dusk + `"/>
	<path d="M8 300c2-52 36-68 84-84l28 30 28-30c48 16 82 32 84 84z" fill="` + shade + `"/>
	<path d="M94 212l26 24 26-24 10 10-22 78h-28l-22-78z" fill="` + linen + `"/>` +
		collars[pick(len(collars))] +
		`<path d="M92 214l-18 14 14 16-8 8 32 48H60zM148 214l18 14-14 16 8 8-32 48h52z" fill="` + cloth + `"/>` +
		head() + top + beard + glasses(pick(3) == 0)
}

func female(pick func(int) int, hair string) string {
	styles := []struct{ back, front string }{
		// Cloche hat over a bob
		{
			`<path d="M70 110c-6 40-4 60 8 74h84c12-14 14-34 8-74z" fill="` + hair + `"/>`,
			`<path d="M68 122c-6-50 18-74 52-74s60 26 54 72c-32-12-70-12-106 2z" fill="` + shade + `"/>
			<path d="M66 124c34-16 76-16 110-4l-1-14c-34-10-76-10-108 4z" fill="` + dusk + `"/>
			<circle cx="164" cy="108" r="11" fill="` + linen + `"/><circle cx="164" cy="108" r="5" fill="` + dusk + `"/>
			<path d="M80 124c26-8 56-8 81-2l-1 10c-26-6-54-6-79 2z" fill="` + shade + `" opacity=".6"/>`,
		},
		// Bob with a fringe
		{
			`<path d="M120 52c-46 0-62 36-56 82 2 26 4 40 12 52h88c8-12 10-26 12-52 6-46-10-82-56-82z" fill="` + hair + `"/>`,
			`<path d="M78 120c-2-40 16-60 42-60s44 20 42 60c-26-8-58-8-84 0z" fill="` + hair + `"/>
			<path d="M80 120c-2 24 0 36 8 46-14-2-20-24-16-50zM160 120c2 24 0 36-8 46 14-2 20-24 16-50z" fill="` + hair + `"/>`,
		},
		// Hair pinned up
		{
			`<circle cx="120" cy="50" r="24" fill="` + hair + `"/>`,
			`<path d="M76 138c-12-52 14-80 44-80s56 28 44 80c-4-26-18-44-44-54-26 10-40 28-44 54z" fill="` + hair + `"/>`,
		},
	}
	necklaces := []string{
		``,
		// Pearls
		`<path d="M90 222c8 34 52 34 60 0" fill="none" stroke="` + linen + `" stroke-width="7" stroke-linecap="round" stroke-dasharray=".1 9"/>`,
		// Pendant
		`<path d="M94 220l26 40 26-40" fill="none" stroke="` + linen + `" stroke-width="2"/><circle cx="120" cy="262" r="7" fill="` + linen + `"/>`,
	}

	style := styles[pick(len(styles))]

	return style.back +
		`<path d="M100 190h40v26c10 6 20 8 26 10l-46 56-46-56c6-2 16-4 26-10z" fill="` + skin + `"/>
	<path d="M122 190h18v26c10 6 20 8 26 10l-44 54z" fill="` + dusk + `"/>
	<path d="M24 300c2-46 24-66 56-78 6 32 22 48 40 48s34-16 40-48c32 12 54 32 56 78z" fill="` + shade + `"/>` +
		necklaces[pick(len(necklaces))] +
		head() + eyes() +
		`<path d="M110 176c4-4 7-4 10-2 3-2 6-2 10 2-6 8-14 8-20 0z" fill="` + shade + `"/>` +
		style.front + glasses(pick(4) == 0)
}

// head is lit from the left
func head() string {
	return `<path d="M79 126c0-36 16-56 41-56s41 20 41 56c0 40-18 76-41 76s-41-36-41-76z" fill="` + skin + `"/>
	<path d="M124 70c23 2 37 22 37 56 0 40-18 76-41 76 10-14 8-26 4-34 10-2 10-8 4-16-6-20-10-50-4-82z" fill="` + dusk + `"/>
	<path d="M112 182c6 2 12 2 18-1" fill="none" stroke="` + shade + `" stroke-width="3" stroke-linecap="round"/>`
}

func eyes() string {
	return `<g fill="none" stroke="` + shade + `" stroke-linecap="round">
	<path d="M91 122c6-5 13-5 18-1M131 121c5-4 12-4 18 1" stroke-width="4"/>
	<path d="M95 135c4-3 8-3 12 0M133 135c4-3 8-3 12 0" stroke-width="5"/></g>`
}

func glasses(wears bool) string {
	if !wears {
		return ""
	}

	return strings.Join([]string{
		`<g fill="` + linen + `" fill-opacity=".85" stroke="` + shade + `" stroke-width="4">`,
		`<circle cx="101" cy="136" r="14"/><circle cx="139" cy="136" r="14"/>`,
		`<path d="M115 134c3-3 7-3 10 0" fill="none"/></g>`,
	}, "")
}
