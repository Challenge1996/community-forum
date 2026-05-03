<template>
  <div class="user-detail-container">
    <el-card v-if="loading" class="loading-card">
      <el-skeleton :rows="6" animated />
    </el-card>

    <template v-else-if="!userInfo">
      <el-empty description="用户不存在" />
    </template>

    <template v-else>
      <el-card class="user-info-card">
        <div class="user-profile-header">
          <el-avatar :size="80" :src="userInfo.avatar">
            <el-icon :size="40"><User /></el-icon>
          </el-avatar>

          <div class="user-basic-info">
            <div class="user-name-row">
              <h2 class="user-name">{{ userInfo.nickname || userInfo.username }}</h2>
              <span class="user-role" :class="userInfo.role">
                {{ userInfo.role === 'admin' ? '管理员' : '普通用户' }}
              </span>
            </div>

            <p class="user-bio">{{ userInfo.bio || '这个人很懒，什么都没留下...' }}</p>

            <div class="user-stats">
              <span class="stat-item">
                <span class="stat-value">{{ postCount }}</span>
                <span class="stat-label">帖子</span>
              </span>
            </div>
          </div>
        </div>
      </el-card>

      <el-card class="posts-card" style="margin-top: 20px">
        <template #header>
          <h3>发布的帖子</h3>
        </template>

        <div v-if="loadingPosts" class="loading-container">
          <el-icon class="is-loading" :size="32">
            <Loading />
          </el-icon>
        </div>

        <div v-else-if="posts.length === 0" class="empty-container">
          <el-empty description="暂无发布的帖子" />
        </div>

        <div v-else>
          <div
            v-for="post in posts"
            :key="post.id"
            class="post-item"
            @click="goToPostDetail(post.id)"
          >
            <div class="post-header">
              <h4 class="post-title">{{ post.title }}</h4>
            </div>

            <div class="post-preview" v-if="post.cover_image">
              <el-image
                :src="post.cover_image"
                :preview-src-list="[post.cover_image]"
                fit="cover"
                class="cover-image"
              />
            </div>

            <div class="post-footer">
              <div class="post-stats">
                <span class="stat-item">
                  <el-icon><View /></el-icon>
                  {{ post.view_count }}
                </span>
                <span class="stat-item">
                  <el-icon><ChatDotRound /></el-icon>
                  {{ post.comment_count }}
                </span>
                <span class="stat-item">
                  <el-icon><Star /></el-icon>
                  {{ post.like_count }}
                </span>
                <span class="stat-item">
                  <el-icon><Clock /></el-icon>
                  {{ formatTime(post.created_at) }}
                </span>
              </div>
            </div>
          </div>

          <el-pagination
            v-model:current-page="page"
            :page-size="pageSize"
            :total="total"
            layout="prev, pager, next"
            @current-change="fetchPosts"
            class="pagination"
          />
        </div>
      </el-card>
    </template>
  </div>
</template>

<script setup>
import { ref, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import dayjs from 'dayjs'
import { userApi } from '../api/user'
import { postApi } from '../api/post'

const route = useRoute()
const router = useRouter()

const loading = ref(true)
const loadingPosts = ref(false)
const userInfo = ref(null)
const posts = ref([])
const postCount = ref(0)
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)

async function fetchUserInfo() {
  loading.value = true
  try {
    const userId = route.params.id
    const res = await userApi.getUserInfo(userId)
    if (res.code === 200) {
      userInfo.value = res.data
    } else {
      userInfo.value = null
    }
  } catch (error) {
    console.error('获取用户信息失败:', error)
    userInfo.value = null
  } finally {
    loading.value = false
  }
}

async function fetchPosts() {
  if (!route.params.id) return

  loadingPosts.value = true
  try {
    const res = await postApi.getList({
      page: page.value,
      page_size: pageSize.value,
      user_id: route.params.id
    })
    if (res.code === 200) {
      posts.value = res.data.list || []
      total.value = res.data.total || 0
      if (page.value === 1) {
        postCount.value = res.data.total || 0
      }
    }
  } catch (error) {
    console.error('获取帖子列表失败:', error)
  } finally {
    loadingPosts.value = false
  }
}

function formatTime(time) {
  if (!time) return ''
  return dayjs(time).format('YYYY-MM-DD HH:mm')
}

function goToPostDetail(postId) {
  router.push(`/post/${postId}`)
}

watch(
  () => route.params.id,
  () => {
    fetchUserInfo()
    page.value = 1
    fetchPosts()
  },
  { immediate: true }
)

onMounted(() => {
  fetchUserInfo()
  fetchPosts()
})
</script>

<style lang="scss" scoped>
.user-detail-container {
  max-width: 900px;
  margin: 0 auto;

  .loading-card {
    padding: 20px;
  }

  .user-info-card {
    .user-profile-header {
      display: flex;
      gap: 24px;
      align-items: flex-start;
    }

    .user-basic-info {
      flex: 1;

      .user-name-row {
        display: flex;
        align-items: center;
        gap: 12px;
        margin-bottom: 12px;

        .user-name {
          margin: 0;
          font-size: 24px;
          font-weight: 600;
          color: #333;
        }

        .user-role {
          font-size: 12px;
          padding: 4px 12px;
          border-radius: 4px;

          &.admin {
            background-color: #fef0f0;
            color: #f56c6c;
          }

          &.user {
            background-color: #ecf5ff;
            color: #409EFF;
          }
        }
      }

      .user-bio {
        margin: 0 0 16px 0;
        color: #606266;
        font-size: 14px;
        line-height: 1.6;
      }

      .user-stats {
        display: flex;
        gap: 32px;

        .stat-item {
          display: flex;
          align-items: baseline;
          gap: 4px;

          .stat-value {
            font-size: 20px;
            font-weight: 600;
            color: #409EFF;
          }

          .stat-label {
            font-size: 13px;
            color: #909399;
          }
        }
      }
    }
  }

  .posts-card {
    h3 {
      margin: 0;
      font-size: 18px;
      color: #333;
    }

    .post-item {
      padding: 20px 0;
      border-bottom: 1px solid #f0f0f0;
      cursor: pointer;
      transition: background-color 0.3s;

      &:last-child {
        border-bottom: none;
      }

      &:hover {
        background-color: #fafafa;
        margin: 0 -20px;
        padding: 20px;
        border-radius: 4px;
      }

      .post-header {
        .post-title {
          margin: 0 0 12px 0;
          font-size: 18px;
          color: #333;
          font-weight: 500;

          &:hover {
            color: #409EFF;
          }
        }
      }

      .post-preview {
        margin-bottom: 12px;

        .cover-image {
          width: 200px;
          height: 120px;
          border-radius: 4px;
        }
      }

      .post-footer {
        .post-stats {
          display: flex;
          gap: 20px;

          .stat-item {
            display: flex;
            align-items: center;
            gap: 4px;
            color: #909399;
            font-size: 13px;
          }
        }
      }
    }

    .pagination {
      margin-top: 20px;
      display: flex;
      justify-content: center;
    }
  }

  .loading-container,
  .empty-container {
    padding: 40px 0;
    text-align: center;
  }
}
</style>
