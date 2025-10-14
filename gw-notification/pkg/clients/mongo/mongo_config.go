package mongo

type MongoConfig struct {
	Url        string `yaml:"url"`
	DBName     string `yaml:"db_name"`
	Collection string `yaml:"collection"`
}
