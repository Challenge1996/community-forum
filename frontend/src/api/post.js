import request from '../utils/request'

export const postApi = {
  getList(params) {
    const queryString = Object.entries(params || {})
      .filter(([_, v]) => v !== undefined && v !== null && v !== '')
      .map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(v)}`)
      .join('&')
    return request.get(`/post/list${queryString ? '?' + queryString : ''}`)
  },

  getDetail(postId) {
    return request.get(`/post/detail?post_id=${postId}`)
  },

  create(data) {
    return request.post('/post/create', data)
  },

  update(postId, data) {
    return request.put(`/post/update?post_id=${postId}`, data)
  },

  delete(postId) {
    return request.delete(`/post/delete?post_id=${postId}`)
  },

  getCount() {
    return request.get('/post/count')
  },

  toggleTop(data) {
    return request.post('/post/top', data)
  }
}
