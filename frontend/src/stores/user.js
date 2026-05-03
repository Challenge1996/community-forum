import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { userApi } from '../api/user'

export const useUserStore = defineStore('user', () => {
  const userInfo = ref(null)
  const token = ref(localStorage.getItem('token') || '')

  const isLoggedIn = computed(() => !!token.value)
  const isAdmin = computed(() => userInfo.value?.role === 'admin')

  async function login(username, password) {
    const res = await userApi.login({ username, password })
    if (res.code === 200) {
      token.value = res.data.access_token
      userInfo.value = {
        id: res.data.user_id,
        username: res.data.username,
        nickname: res.data.nickname,
        avatar: res.data.avatar,
        role: res.data.role
      }
      localStorage.setItem('token', res.data.access_token)
      localStorage.setItem('userInfo', JSON.stringify(userInfo.value))
      return true
    }
    throw new Error(res.message || '登录失败')
  }

  async function register(data) {
    const res = await userApi.register(data)
    if (res.code === 200) {
      return true
    }
    throw new Error(res.message || '注册失败')
  }

  async function fetchCurrentUser() {
    try {
      const res = await userApi.getCurrentUser()
      if (res.code === 200) {
        userInfo.value = res.data
        localStorage.setItem('userInfo', JSON.stringify(res.data))
      }
    } catch (error) {
      console.error('获取用户信息失败:', error)
    }
  }

  async function updateUserInfo(data) {
    const res = await userApi.update(data)
    if (res.code === 200) {
      await fetchCurrentUser()
      return true
    }
    throw new Error(res.message || '更新失败')
  }

  function logout() {
    token.value = ''
    userInfo.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('userInfo')
  }

  function initFromStorage() {
    const storedUserInfo = localStorage.getItem('userInfo')
    if (storedUserInfo) {
      userInfo.value = JSON.parse(storedUserInfo)
    }
  }

  return {
    userInfo,
    token,
    isLoggedIn,
    isAdmin,
    login,
    register,
    fetchCurrentUser,
    updateUserInfo,
    logout,
    initFromStorage
  }
})
