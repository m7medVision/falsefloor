package command

type Handlers struct {
	Login      LoginHandler
	AdminQuery AdminQueryHandler
	Seed       SeedCatalogHandler
}
