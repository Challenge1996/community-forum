import request from '../utils/request'

export const userApi = {
  login(data) {
    return request.post('/user/login', data)
  },

  register(data) {
    return request.post('/user/register', data)
  },

  getCurrentUser() {
    return request.get('/user/current')
  },

  getUserInfo(userId) {
    return request.get(`/user/info?user_id=${userId}`)
  },

  update(data) {
    return request.put('/user/update', data)
  }
}
