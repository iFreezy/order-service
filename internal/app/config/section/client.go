package section

type Client struct {
	Catalog ClientCatalog
}

type ClientCatalog struct {
	GrpcAddress string `split_words:"true" required:"true"`
}
