package user_test

import (
	"context"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

// fakeTokens issues "token-<user id>" so tests can check which user a token is for.
type fakeTokens struct{}

func (fakeTokens) Issue(id valueobject.ID) (string, error) { return "token-" + id.String(), nil }

// fixture wires every user use case to the same in-memory repository.
type fixture struct {
	users    *testsupport.InMemoryUsers
	register user.RegisterUser
	login    user.LoginUser
	getMe    user.GetMe
	updateMe user.UpdateMe
	deleteMe user.DeleteMe
}

func newFixture() fixture {
	users := testsupport.NewInMemoryUsers()
	tx := testsupport.NoTx{}
	hasher := testsupport.PlainHasher{}
	return fixture{
		users:    users,
		register: user.RegisterUser{Users: users, Hasher: hasher, Tokens: fakeTokens{}, Tx: tx},
		login:    user.LoginUser{Users: users, Hasher: hasher, Tokens: fakeTokens{}, DummyHash: "x"},
		getMe:    user.GetMe{Users: users},
		updateMe: user.UpdateMe{Users: users, Tx: tx},
		deleteMe: user.DeleteMe{Users: users, AccountData: &testsupport.InMemoryAccountData{}, Tx: tx},
	}
}

func (f fixture) mustRegister(t *testing.T, email string) dto.RegisterUserResponseDTO {
	t.Helper()
	out, err := f.register.Execute(context.Background(), dto.RegisterUserRequestDTO{Name: "Jorge", Email: email, Password: "s3cret-pass"})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	return out
}

// idOf parses the ID of a returned user, to look it up in the fake repository or to act
// as that user.
func idOf(t *testing.T, u dto.UserDTO) valueobject.ID {
	t.Helper()
	id, err := valueobject.FromString(u.ID)
	if err != nil {
		t.Fatalf("invalid user ID %q: %v", u.ID, err)
	}
	return id
}
