package controllers

import (
	"github.com/gin-gonic/gin"
	"github.com/shobanchiddarth/go-crud/initializers"
	"github.com/shobanchiddarth/go-crud/models"
)



func PostsCreate(c *gin.Context) {
	// get data off requests body
	var body struct {
		Body string
		Title string
	}

	c.Bind(&body)


	// create new post
	post := models.Post{Title: body.Title, Body: body.Body}

	result := initializers.DB.Create(&post)

	// respond with new post data

	if (result.Error!=nil) {
		c.Status(400)
		return
	}

	c.JSON(200, gin.H{
		"post": post,	
	})
}


func PostsList(c *gin.Context) {
	// Get the posts
	var posts []models.Post
	initializers.DB.Find(&posts)


	// respond with them
	c.JSON(200, gin.H{
		"posts": posts,
	})
}

func PostShow(c *gin.Context) {
	// get id off url
	index := c.Param("id")

	// find the post
	var post models.Post
	initializers.DB.First(&post, index)

	// return it
	c.JSON(200, gin.H{
		"post": post,
	})
}

func PostUpdate(c *gin.Context) {
	// get id off url
	id := c.Param("id")

	// get (new) data off request body
	var body struct {
		Body string
		Title string
	}

	c.Bind(&body)

	// find the post
	var post models.Post
	initializers.DB.First(&post, id)


	// update it
	initializers.DB.Model(&post).Updates(models.Post{
		Title: body.Title,
		Body: body.Title,
    }) 


	// respond with (new, updated) data
	c.JSON(200, gin.H{
		"post": post,
	})
}

func PostsDelete(c *gin.Context) {
	// get id off path
	id := c.Param("id")

	// delete post
	initializers.DB.Delete(&models.Post{}, id)

	// return ok
	c.Status(200)
}
