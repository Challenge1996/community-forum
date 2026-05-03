import request from '../utils/request'

export const commentApi = {
  getList(postId, page = 1, pageSize = 10) {
    return request.get(`/comment/list?post_id=${postId}&page=${page}&page_size=${pageSize}`)
  },

  create(data) {
    return request.post('/comment/create', data)
  },

  delete(commentId) {
    return request.delete(`/comment/delete?comment_id=${commentId}`)
  }
}

export const likeApi = {
  toggle(data) {
    return request.post('/like/toggle', data)
  }
}
