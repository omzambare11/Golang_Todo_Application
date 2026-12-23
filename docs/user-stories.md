# User stories

## Auth service

### US-1: Register
As a new user, I want to create an account, so that I can save my own todos.

- A valid email and password give status 201 and my user id.
- The password is never returned.
- A wrong email gives 400.
- A password shorter than 8 or longer than 72 characters gives 400.
- An email that is already used gives 409.

Feature: `features/auth/register.feature`

### US-2: Login
As a user, I want to log in, so that I can use the app.

- The right email and password give status 200 and a token.
- A wrong password or unknown email gives 401 with the same message.

Feature: `features/auth/login.feature`

### US-3: See my account
As a logged-in user, I want to see my account, so that I know who is logged in.

- A valid token gives status 200 and my email.
- A missing or wrong token gives 401.

Feature: `features/auth/me.feature`

### US-4: Logout
As a logged-in user, I want to log out, so that nobody can use my token again.

- Logout gives status 204.
- After logout the same token gives 401 in both services.

Feature: `features/auth/logout.feature`

## Todo service

Every todo API needs a token. Without one the answer is 401.

### US-5: Create a todo
As a user, I want to create a todo, so that I can remember my work.

- A title gives status 201. The todo has an id and `completed` is false.
- Description and due date are optional.
- An empty title, or one longer than 100 characters, gives 400.
- A due date in the past or in a wrong format gives 400.

Feature: `features/todo/create_todo.feature`

### US-6: See all my todos
As a user, I want to see all my todos, so that I know what is pending.

- I get status 200 and my todos in the order I created them.
- With no todos I get an empty list.
- I never see the todos of other users.

Feature: `features/todo/list_todos.feature`

### US-7: See one todo
As a user, I want to open one todo, so that I can check its details.

- My todo gives status 200.
- A todo that does not exist, or belongs to someone else, gives 404.
- An id that is not a number gives 400.

Feature: `features/todo/get_todo.feature`

### US-8: Update a todo
As a user, I want to change a todo or mark it done, so that my list stays correct.

- Only the fields I send are changed.
- The same rules as create apply to the title and due date.
- A todo that does not exist, or belongs to someone else, gives 404.

Feature: `features/todo/update_todo.feature`

### US-9: Delete a todo
As a user, I want to delete a todo, so that I can remove work I don't need.

- My todo is deleted and I get status 204.
- After that, opening it gives 404.
- A todo that does not exist, or belongs to someone else, gives 404.

Feature: `features/todo/delete_todo.feature`
