import request from '../utils/request'

export const categoryApi = {
  getList(status) {
    const queryString = status ? `?status=${status}` : ''
    return request.get(`/category/list${queryString}`)
  },

  getTree() {
    return request.get('/category/tree')
  },

  getDetail(categoryId) {
    return request.get(`/category/detail?category_id=${categoryId}`)
  },

  create(data) {
    return request.post('/category/create', data)
  },

  update(categoryId, data) {
    return request.put(`/category/update?category_id=${categoryId}`, data)
  },

  delete(categoryId) {
    return request.delete(`/category/delete?category_id=${categoryId}`)
  }
}
