package schemas

// This is the request to create short-url for the link in request.
type ShortenInput struct {
	Link          string `json:"link"`
	Authorization string `json:"authorization"`
}

var ShortenURLInputSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"link": map[string]any{
			"type":        "string",
			"description": "Link here is the long url for which we will create the short code",
		},
		"authorization": map[string]any{
			"type":        "string",
			"description": "This authorization will be then used to pass in the protected routes to validate the users profile",
		},
	},
	"required": []string{"link", "authorization"},
}

// This is the response for the above request - link is the expanded for which we have created the shorten code.
type ShortenOutput struct {
	Link       string `json:"link"`
	ShortenURL string `json:"shorten_url"`
}

type ShortenResponse struct {
	ShortenResponse ShortenOutput `json:"response"`
}

// This is the request to get the expanded link for the shorten code.
type ResolveInput struct {
	Code string `json:"code"`
}

// json-schema for ResolveInput
var ResolveInputJsonSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"code": map[string]any{
			"type":        "string",
			"description": "We will fetch the long link for this short code",
		},
	},
	"required": []string{"code"},
}

//{
//     "response": {
//         "shorten_code": "681c58edb2",
//         "link": "http://www.youtube.com"
//     }
// }

// This is the response for the shorten code which contains - shorten code and corresponding expanded link.
type ResolveOutput struct {
	Response Response `json:"response"`
}

type Response struct {
	Link        string `json:"link"`
	ShortenCode string `json:"shorten_code"`
}

type AuthoriseUserGoReflection struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

var AuthoriseUserInputSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"email": map[string]any{
			"type":        "string",
			"description": "This field is an email to authorise the user",
		},
		"password": map[string]any{
			"type":        "string",
			"description": "This field is the password which will help us in authorising the user",
		},
	},
	"required": []string{"email", "password"},
}

type LoginResponseOutput struct {
	LoginResponse `json:"response"`
}

type LoginResponse struct {
	LoginSessionCreated bool   `json:"login_session_created"`
	TokenString         string `json:"token_string"`
}
