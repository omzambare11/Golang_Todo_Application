// Package e2e runs the gherkin features against the complete API.
//
// By default it starts both services inside the test.
// Set AUTH_URL and TODO_URL to test a deployed app instead.
package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/cucumber/godog"
	"github.com/go-kit/log"
	"github.com/google/uuid"

	"github.com/omzambare11/Golang_Todo_Application/internal/auth"
	"github.com/omzambare11/Golang_Todo_Application/internal/shared"
	"github.com/omzambare11/Golang_Todo_Application/internal/todo"
)

const defaultPassword = "password123"

func TestFeatures(t *testing.T) {
	authURL, todoURL := os.Getenv("AUTH_URL"), os.Getenv("TODO_URL")
	if (authURL == "") != (todoURL == "") {
		t.Fatal("set both AUTH_URL and TODO_URL, or none")
	}
	if authURL == "" {
		authURL, todoURL = startServices(t)
	}

	suite := godog.TestSuite{
		ScenarioInitializer: func(sc *godog.ScenarioContext) { addSteps(sc, authURL, todoURL) },
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"../features"},
			Strict:   true,
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("some features failed")
	}
}

// startServices runs both services with real SQLite files and a test Valkey.
func startServices(t *testing.T) (authURL, todoURL string) {
	t.Helper()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	dir, logger := t.TempDir(), log.NewNopLogger()

	client, err := shared.OpenValkey(miniredis.RunT(t).Addr())
	check(err)
	t.Cleanup(client.Close)
	tokens, err := shared.NewTokens(uuid.NewString(), client)
	check(err)

	authDB, err := shared.OpenDB(filepath.Join(dir, "auth.db"), auth.Schema)
	check(err)
	t.Cleanup(func() { _ = authDB.Close() })
	todoDB, err := shared.OpenDB(filepath.Join(dir, "todo.db"), todo.Schema)
	check(err)
	t.Cleanup(func() { _ = todoDB.Close() })

	authServer := httptest.NewServer(auth.NewHTTPHandler(
		auth.NewService(auth.NewRepository(authDB), tokens), tokens, logger))
	t.Cleanup(authServer.Close)
	todoServer := httptest.NewServer(todo.NewHTTPHandler(
		todo.NewService(todo.NewCachedRepository(todo.NewRepository(todoDB), client, logger)), tokens, logger))
	t.Cleanup(todoServer.Close)
	return authServer.URL, todoServer.URL
}

// apiTest keeps the data of one scenario.
type apiTest struct {
	authURL, todoURL string
	emailEnd         string // makes emails new in every scenario
	token            string
	todoID           int64
	status           int
	body             string
}

func addSteps(sc *godog.ScenarioContext, authURL, todoURL string) {
	a := &apiTest{authURL: authURL, todoURL: todoURL}
	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		a.emailEnd = "@" + uuid.NewString() + ".example.com"
		return ctx, nil
	})

	sc.Step(`^a user "([^"]*)" with password "([^"]*)" exists$`, a.userExists)
	sc.Step(`^I am logged in as "([^"]*)"$`, a.loggedInAs)
	sc.Step(`^I am not logged in$`, func() { a.token = "" })
	sc.Step(`^I use the token "([^"]*)"$`, func(token string) { a.token = token })
	sc.Step(`^I register with email "([^"]*)" and password "([^"]*)"$`, a.register)
	sc.Step(`^I register with a password of (\d+) characters$`, func(n int) error {
		return a.register("long@example.com", strings.Repeat("a", n))
	})
	sc.Step(`^I login with email "([^"]*)" and password "([^"]*)"$`, a.login)
	sc.Step(`^a todo "([^"]*)" exists$`, a.todoExists)
	sc.Step(`^I create a todo with a title of (\d+) characters$`, func(n int) error {
		return a.send("POST", "/todos", toJSON(map[string]string{"title": strings.Repeat("a", n)}))
	})
	sc.Step(`^I send "([^"]*)" request to "([^"]*)"$`, func(method, path string) error {
		return a.send(method, path, "")
	})
	sc.Step(`^I send "([^"]*)" request to "([^"]*)" with body:$`, func(method, path string, body *godog.DocString) error {
		return a.send(method, path, body.Content)
	})

	sc.Step(`^the response code should be (\d+)$`, a.codeShouldBe)
	sc.Step(`^the response field "([^"]*)" should be "([^"]*)"$`, a.fieldShouldBe)
	sc.Step(`^the response should contain "([^"]*)"$`, func(text string) error {
		if !strings.Contains(a.body, text) {
			return fmt.Errorf("%q is not in the response: %s", text, a.body)
		}
		return nil
	})
	sc.Step(`^the response should not contain "([^"]*)"$`, func(text string) error {
		if strings.Contains(a.body, text) {
			return fmt.Errorf("%q should not be in the response: %s", text, a.body)
		}
		return nil
	})
	sc.Step(`^the response should have (\d+) todos$`, a.shouldHaveTodos)
	sc.Step(`^todo (\d+) in the list should be "([^"]*)"$`, a.todoInListShouldBe)
}

func (a *apiTest) userExists(email, password string) error {
	if err := a.register(email, password); err != nil {
		return err
	}
	return a.codeShouldBe(http.StatusCreated)
}

func (a *apiTest) loggedInAs(email string) error {
	if err := a.userExists(email, defaultPassword); err != nil {
		return err
	}
	if err := a.login(email, defaultPassword); err != nil {
		return err
	}
	if err := a.codeShouldBe(http.StatusOK); err != nil {
		return err
	}
	var response struct{ Token string }
	err := json.Unmarshal([]byte(a.body), &response)
	a.token = response.Token
	return err
}

func (a *apiTest) register(email, password string) error {
	return a.send("POST", "/auth/register", toJSON(map[string]string{"email": a.unique(email), "password": password}))
}

func (a *apiTest) login(email, password string) error {
	return a.send("POST", "/auth/login", toJSON(map[string]string{"email": a.unique(email), "password": password}))
}

func (a *apiTest) todoExists(title string) error {
	if err := a.send("POST", "/todos", toJSON(map[string]string{"title": title})); err != nil {
		return err
	}
	if err := a.codeShouldBe(http.StatusCreated); err != nil {
		return err
	}
	var created struct{ ID int64 }
	err := json.Unmarshal([]byte(a.body), &created)
	a.todoID = created.ID
	return err
}

// send calls the right service. "{id}" becomes the id of the last created todo.
func (a *apiTest) send(method, path, body string) error {
	url := a.todoURL
	if strings.HasPrefix(path, "/auth/") {
		url = a.authURL
	}
	path = strings.ReplaceAll(path, "{id}", fmt.Sprint(a.todoID))

	req, err := http.NewRequest(method, url+path, strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if a.token != "" {
		req.Header.Set("Authorization", "Bearer "+a.token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	a.status, a.body = resp.StatusCode, string(data)
	return err
}

func (a *apiTest) codeShouldBe(code int) error {
	if a.status != code {
		return fmt.Errorf("want status %d, got %d: %s", code, a.status, a.body)
	}
	return nil
}

func (a *apiTest) fieldShouldBe(field, want string) error {
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(a.body), &data); err != nil {
		return fmt.Errorf("response is not a JSON object: %s", a.body)
	}
	if got := fmt.Sprint(data[field]); got != a.unique(want) {
		return fmt.Errorf("want %s to be %q, got %q", field, a.unique(want), got)
	}
	return nil
}

func (a *apiTest) list() ([]todo.Todo, error) {
	var todos []todo.Todo
	if err := json.Unmarshal([]byte(a.body), &todos); err != nil {
		return nil, fmt.Errorf("response is not a list of todos: %s", a.body)
	}
	return todos, nil
}

func (a *apiTest) shouldHaveTodos(count int) error {
	todos, err := a.list()
	if err == nil && len(todos) != count {
		err = fmt.Errorf("want %d todos, got %d", count, len(todos))
	}
	return err
}

func (a *apiTest) todoInListShouldBe(position int, title string) error {
	todos, err := a.list()
	if err != nil {
		return err
	}
	if position < 1 || position > len(todos) || todos[position-1].Title != title {
		return fmt.Errorf("todo %d is not %q: %s", position, title, a.body)
	}
	return nil
}

func (a *apiTest) unique(email string) string {
	return strings.Replace(email, "@example.com", a.emailEnd, 1)
}

func toJSON(v interface{}) string {
	data, _ := json.Marshal(v)
	return string(data)
}
