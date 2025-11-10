package sample

// @Service(name="auth", type="shared")
type AuthService struct {
	// @Inject(type="database")
	// @Required
	DB string

	// @Config(key="auth.timeout")
	Timeout int
}

// @Handler(path="/api/auth", method="POST")
// @Middleware(name="cors")
func AuthHandler() {}

// @Cache(ttl="300")
func (a *AuthService) Login(username string) error {
	return nil
}

// @Validate(required="true")
func (a *AuthService) Logout() {}
