package app

import "github.com/danielgtaylor/huma/v2"

type module struct {
	rest func(api huma.API, d *deps)
}

func modules() []module {
	return []module{staffModule(), decoyModule()}
}

func registerREST(d *deps) func(api huma.API) {
	return func(api huma.API) {
		for _, m := range modules() {
			if m.rest != nil {
				m.rest(api, d)
			}
		}
	}
}
