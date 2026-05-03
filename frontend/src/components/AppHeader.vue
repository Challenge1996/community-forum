<template>
  <el-header class="app-header">
    <div class="header-container">
      <div class="logo" @click="goHome">
        <el-icon :size="28" color="#409EFF">
          <ChatDotRound />
        </el-icon>
        <span class="logo-text">社区论坛</span>
      </div>
      
      <el-menu
        :default-active="activeMenu"
        mode="horizontal"
        background-color="transparent"
        text-color="#333"
        active-text-color="#409EFF"
        class="header-menu"
      >
        <el-menu-item index="/home" @click="goHome">
          <el-icon><House /></el-icon>
          <span>首页</span>
        </el-menu-item>
        <el-menu-item 
          v-if="userStore.isLoggedIn" 
          index="/my/posts" 
          @click="goMyPosts"
        >
          <el-icon><Document /></el-icon>
          <span>我的帖子</span>
        </el-menu-item>
      </el-menu>

      <div class="header-right">
        <template v-if="userStore.isLoggedIn">
          <el-button type="primary" @click="goCreatePost">
            <el-icon><Plus /></el-icon>
            发布帖子
          </el-button>
          
          <el-dropdown @command="handleCommand">
            <div class="user-info">
              <el-avatar :size="32" :src="userStore.userInfo?.avatar">
                <el-icon><User /></el-icon>
              </el-avatar>
              <span class="username">{{ userStore.userInfo?.nickname || userStore.userInfo?.username }}</span>
              <el-icon><ArrowDown /></el-icon>
            </div>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">
                  <el-icon><User /></el-icon>
                  个人中心
                </el-dropdown-item>
                <el-dropdown-item command="my-posts">
                  <el-icon><Document /></el-icon>
                  我的帖子
                </el-dropdown-item>
                <el-dropdown-item divided command="logout">
                  <el-icon><SwitchButton /></el-icon>
                  退出登录
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </template>
        
        <template v-else>
          <el-button @click="goLogin">登录</el-button>
          <el-button type="primary" @click="goRegister">注册</el-button>
        </template>
      </div>
    </div>
  </el-header>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '../stores/user'
import { ElMessageBox } from 'element-plus'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const activeMenu = computed(() => route.path)

function goHome() {
  router.push('/home')
}

function goLogin() {
  router.push('/login')
}

function goRegister() {
  router.push('/register')
}

function goCreatePost() {
  router.push('/post/create')
}

function goMyPosts() {
  router.push('/my/posts')
}

function handleCommand(command) {
  switch (command) {
    case 'profile':
      router.push('/user/profile')
      break
    case 'my-posts':
      router.push('/my/posts')
      break
    case 'logout':
      ElMessageBox.confirm('确定要退出登录吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        userStore.logout()
        router.push('/home')
      }).catch(() => {})
      break
  }
}
</script>

<style lang="scss" scoped>
.app-header {
  background-color: #fff;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  padding: 0;
  height: 60px;
  
  .header-container {
    max-width: 1200px;
    margin: 0 auto;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 20px;
  }
  
  .logo {
    display: flex;
    align-items: center;
    gap: 8px;
    cursor: pointer;
    
    .logo-text {
      font-size: 20px;
      font-weight: 600;
      color: #333;
    }
  }
  
  .header-menu {
    border: none;
    flex: 1;
    justify-content: center;
    
    :deep(.el-menu-item) {
      border-bottom: none;
      height: 60px;
      line-height: 60px;
      
      &:hover {
        background-color: #f5f7fa;
      }
    }
  }
  
  .header-right {
    display: flex;
    align-items: center;
    gap: 16px;
    
    .user-info {
      display: flex;
      align-items: center;
      gap: 8px;
      cursor: pointer;
      
      .username {
        max-width: 100px;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
    }
  }
}
</style>
