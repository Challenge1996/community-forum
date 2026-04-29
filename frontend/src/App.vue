<template>
  <el-config-provider :locale="zhCn">
    <div class="app-container">
      <AppHeader v-if="!isLoginPage" />
      <main class="main-content">
        <router-view />
      </main>
      <AppFooter v-if="!isLoginPage" />
    </div>
  </el-config-provider>
</template>

<script setup>
import { computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import zhCn from 'element-plus/dist/locale/zh-cn.mjs'
import AppHeader from './components/AppHeader.vue'
import AppFooter from './components/AppFooter.vue'
import { useUserStore } from './stores/user'

const route = useRoute()
const userStore = useUserStore()

const isLoginPage = computed(() => {
  return route.path === '/login' || route.path === '/register'
})

watch(
  () => route.path,
  () => {
    const token = localStorage.getItem('token')
    if (token && !userStore.isLoggedIn) {
      userStore.fetchCurrentUser()
    }
  },
  { immediate: true }
)
</script>

<style lang="scss">
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

html, body {
  height: 100%;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
}

.app-container {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background-color: #f5f7fa;
}

.main-content {
  flex: 1;
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;
  width: 100%;
}
</style>
