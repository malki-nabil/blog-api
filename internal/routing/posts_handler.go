package routing

import (
	"errors"
	"net/http"
	"strconv"
)

type PostInput struct {
    Title string `json:"title"`
    Content string `json:"content"`
}

func (router *Router) HandleCreatePost(writer http.ResponseWriter, request *http.Request) {
    user := CurrentUser(request)

    var postInput PostInput
    if err := DecodeJSON(writer, request, &postInput); err != nil {
        WriteError(writer, http.StatusBadRequest, "Invalid request body")
        return
    }

    post, err := router.postService.Create(request.Context(), user.ID, postInput.Title, postInput.Content)
    if err != nil {
        router.HandleServiceError(writer, request, err)
        return
    }

    WriteJSON(writer, http.StatusCreated, NewPostResponse(post))
}

func (router *Router) HandleListUserposts(writer http.ResponseWriter, request *http.Request) {
    user := CurrentUser(request)

    posts, err := router.postService.List(request.Context(), user.ID)
    if err != nil {
        router.HandleServiceError(writer, request, err)
        return
    }

    postResponses := make([]PostResponse, 0, len(posts))
    for _, post := range posts {
        postResponses = append(postResponses, NewPostResponse(post))
    }

    WriteJSON(writer, http.StatusOK, PostsRespose{ Posts: postResponses })
}

func (router *Router) HandleGetPost(writer http.ResponseWriter, request *http.Request) {
    user := CurrentUser(request)

    postID, err := pasrePostID(request)
    if err != nil {
        WriteError(writer, http.StatusBadRequest, err.Error())
        return
    }

    post, err := router.postService.GetByID(request.Context(), user.ID, postID)
    if err != nil {
        router.HandleServiceError(writer, request, err)
        return
    }

    WriteJSON(writer, http.StatusOK, NewPostResponse(post))
}

func (router *Router) HandleUpdatePost(writer http.ResponseWriter, request *http.Request) {
    user := CurrentUser(request)

    postID, err := pasrePostID(request)
    if err != nil {
        WriteError(writer, http.StatusBadRequest, err.Error())
        return
    }

    var postInput PostInput
    if err := DecodeJSON(writer, request, &postInput); err != nil {
        router.HandleServiceError(writer, request, err)
        return
    }

    post, err := router.postService.Update(request.Context(), user.ID, postID, postInput.Title, postInput.Content)
    if err != nil {
        router.HandleServiceError(writer, request, err)
        return
    }

    WriteJSON(writer, http.StatusOK, NewPostResponse(post))
}

func (router *Router) HandleDeletePost(writer http.ResponseWriter, request *http.Request) {
    user := CurrentUser(request)

    postID, err := pasrePostID(request)
    if err != nil {
        WriteError(writer, http.StatusBadRequest, err.Error())
        return
    }

    if err := router.postService.Delete(request.Context(), user.ID, postID); err != nil {
        router.HandleServiceError(writer, request, err)
        return
    }

    writer.WriteHeader(http.StatusNoContent)
}


func pasrePostID(request *http.Request) (int64, error) {
    postID, err := strconv.ParseInt(request.PathValue("id"), 10, 64)
    if err != nil || postID <= 0 {
        return 0, errors.New("Invalid post id")
    }

    return postID, nil
}
