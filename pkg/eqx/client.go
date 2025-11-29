package eqx

// Client 易企秀游戏客户端
type Client struct {
	encodeId   string
	code       string
	creationId int
	pt         string
}

func NewClient(opts ...Option) *Client {
	c := &Client{
		pt: "1759133824000",
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

type Option func(c *Client)

func WithEncodeId(encodeId string) Option {
	return func(c *Client) {
		c.encodeId = encodeId
	}
}

func WithCode(code string) Option {
	return func(c *Client) {
		c.code = code
	}
}

func WithCreationId(creationId int) Option {
	return func(c *Client) {
		c.creationId = creationId
	}
}

func WithPt(pt string) Option {
	return func(c *Client) {
		c.pt = pt
	}
}
