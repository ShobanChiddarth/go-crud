## API Docs

### `/posts`

#### GET `/posts`

Gives all posts

#### GET `/posts/{id}`

Gives post with `id`

#### POST `/posts`

body:
```json
{
    "Title": "my-title",
    "Body": "my-body"
}
```

Creates post and returns it

#### PUT `/posts/{id}`

body:
```json
{
    "Title": "my-title",
    "Body": "my-body"
}
```

Updates post with `id` with given body

#### DELETE `/posts/{id}`

Deletes post with `id`
