<template>
  <div class="home-container">
    <el-row :gutter="20">
      <el-col :span="6">
        <el-card class="category-card">
          <template #header>
            <div class="card-header">
              <h3>板块导航</h3>
              <el-button
                type="text"
                @click="currentCategoryId = 0; fetchPosts()"
                :class="{ 'active-link': currentCategoryId === 0 }"
              >
                全部帖子
              </el-button>
            </div>
          </template>

          <el-tree
            v-if="categoryTree.length > 0"
            :data="categoryTree"
            :props="defaultProps"
            :expand-on-click-node="false"
            default-expand-all
            node-key="id"
            @node-click="handleCategoryClick"
            class="category-tree"
          >
            <template #default="{ node, data }">
              <div class="tree-node">
                <span
                  class="node-name"
                  :class="{ 'active-node': currentCategoryId === data.id }"
                  @click="handleCategoryClick(data, node)"
                >
                  {{ data.name }}
                  <span v-if="data.post_count > 0" class="post-count">
                    ({{ data.post_count }})
                  </span>
                </span>
              </div>
            </template>
          </el-tree>

          <el-empty v-else description="加载中..." />
        </el-card>

        <el-card v-if="userStore.isLoggedIn" class="user-card">
          <template #header>
            <h3>我的信息</h3>
          </template>

          <div class="user-info-section">
            <el-avatar :size="64" :src="userStore.userInfo?.avatar">
              <el-icon :size="32"><User /></el-icon>
            </el-avatar>
            <div class="user-details">
              <div class="user-name">{{ userStore.userInfo?.nickname || userStore.userInfo?.username }}</div>
              <div class="user-role">{{ userStore.isAdmin ? '管理员' : '普通用户' }}</div>
            </div>
          </div>

          <el-divider />

          <div class="user-stats">
            <div class="stat-item" @click="goToMyPosts">
              <div class="stat-value">{{ postCount.published }}</div>
              <div class="stat-label">帖子数</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">{{ postCount.total }}</div>
              <div class="stat-label">总计</div>
            </div>
          </div>

          <el-button type="primary" @click="goToCreatePost" style="width: 100%; margin-top: 16px">
            <el-icon><Plus /></el-icon>
            发布新帖
          </el-button>
        </el-card>

        <el-card v-else class="welcome-card">
          <template #header>
            <h3>欢迎来到社区论坛</h3>
          </template>

          <p>注册账号即可参与讨论，分享你的想法！</p>

          <div class="welcome-actions">
            <el-button type="primary" @click="goToLogin">登录</el-button>
            <el-button @click="goToRegister">注册</el-button>
          </div>
        </el-card>

        <el-card class="hot-topics-card">
          <template #header>
            <h3>热门话题</h3>
          </template>

          <el-empty description="暂无热门话题" v-if="hotTopics.length === 0" />

          <div v-else class="hot-topics-list">
            <div
              v-for="(topic, index) in hotTopics"
              :key="index"
              class="topic-item"
            >
              <span class="topic-rank" :class="`rank-${index + 1}`">{{ index + 1 }}</span>
              <span class="topic-title">{{ topic.title }}</span>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="18">
        <el-card class="posts-card">
          <template #header>
            <div class="card-header">
              <h3>{{ currentCategoryName }}</h3>
              <div class="sort-tabs">
                <el-radio-group v-model="sortBy" size="small" @change="fetchPosts">
                  <el-radio-button value="last_comment">最新回复</el-radio-button>
                  <el-radio-button value="created">最新发布</el-radio-button>
                  <el-radio-button value="oldest">最早发布</el-radio-button>
                </el-radio-group>
              </div>
            </div>
          </template>

          <div v-if="loading" class="loading-container">
            <el-icon class="is-loading" :size="32">
              <Loading />
            </el-icon>
          </div>

          <div v-else-if="posts.length === 0" class="empty-container">
            <el-empty description="暂无帖子" />
          </div>

          <div v-else>
            <div
              v-for="post in posts"
              :key="post.id"
              class="post-card"
              @click="goToPostDetail(post.id)"
            >
              <div class="post-top-badge" v-if="post.is_top">
                <el-tag type="danger" size="small" effect="dark">置顶</el-tag>
              </div>

              <div class="post-header">
                <h4 class="post-title">
                  <span v-if="post.is_top" class="top-icon">
                    <el-icon><Top /></el-icon>
                  </span>
                  {{ post.title }}
                </h4>
                <div class="post-category" v-if="post.category">
                  <el-tag size="small" type="info">{{ post.category.name }}</el-tag>
                </div>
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
                <div class="post-author" @click.stop="goToUserProfile(post.user_id)">
                  <el-avatar :size="32" :src="post.author?.avatar">
                    <el-icon><User /></el-icon>
                  </el-avatar>
                  <span class="author-name">{{ post.author?.nickname || post.author?.username }}</span>
                </div>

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
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import dayjs from 'dayjs'
import { useUserStore } from '../stores/user'
import { postApi } from '../api/post'
import { categoryApi } from '../api/category'

const router = useRouter()
const userStore = useUserStore()

const loading = ref(false)
const posts = ref([])
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const sortBy = ref('last_comment')
const currentCategoryId = ref(0)
const categoryTree = ref([])
const postCount = ref({
  total: 0,
  published: 0,
  draft: 0,
  archived: 0
})
const hotTopics = ref([])

const defaultProps = {
  children: 'children',
  label: 'name'
}

const currentCategoryName = computed(() => {
  if (currentCategoryId.value === 0) {
    return '全部帖子'
  }
  const findCategory = (categories, id) => {
    for (const cat of categories) {
      if (cat.id === id) return cat.name
      if (cat.children && cat.children.length > 0) {
        const found = findCategory(cat.children, id)
        if (found) return found
      }
    }
    return null
  }
  return findCategory(categoryTree.value, currentCategoryId.value) || '帖子列表'
})

async function fetchCategoryTree() {
  try {
    const res = await categoryApi.getTree()
    categoryTree.value = res.data || []
  } catch (error) {
    console.error('获取分类树失败:', error)
  }
}

async function fetchPosts() {
  loading.value = true
  try {
    const params = {
      page: page.value,
      page_size: pageSize.value,
      sort_by: sortBy.value
    }
    if (currentCategoryId.value > 0) {
      params.category_id = currentCategoryId.value
    }
    const res = await postApi.getList(params)
    posts.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (error) {
    console.error('获取帖子列表失败:', error)
  } finally {
    loading.value = false
  }
}

async function fetchPostCount() {
  if (!userStore.isLoggedIn) return
  try {
    const res = await postApi.getCount()
    postCount.value = res.data || postCount.value
  } catch (error) {
    console.error('获取帖子数量失败:', error)
  }
}

function handleCategoryClick(data, node) {
  currentCategoryId.value = data.id
  page.value = 1
  fetchPosts()
}

function formatTime(time) {
  return dayjs(time).format('YYYY-MM-DD HH:mm')
}

function goToPostDetail(postId) {
  router.push(`/post/${postId}`)
}

function goToUserProfile(userId) {
  router.push(`/user/${userId}`)
}

function goToMyPosts() {
  router.push('/my/posts')
}

function goToCreatePost() {
  router.push('/post/create')
}

function goToLogin() {
  router.push('/login')
}

function goToRegister() {
  router.push('/register')
}

onMounted(() => {
  fetchCategoryTree()
  fetchPosts()
  fetchPostCount()
})
</script>

<style lang="scss" scoped>
.home-container {
  .category-card {
    margin-bottom: 20px;

    .card-header {
      display: flex;
      justify-content: space-between;
      align-items: center;

      h3 {
        margin: 0;
        font-size: 18px;
        color: #333;
      }

      .active-link {
        font-weight: bold;
        color: #409EFF;
      }
    }

    .category-tree {
      .tree-node {
        width: 100%;

        .node-name {
          cursor: pointer;
          padding: 4px 8px;
          border-radius: 4px;
          display: inline-block;
          width: 100%;

          &:hover {
            background-color: #f5f7fa;
          }

          &.active-node {
            color: #409EFF;
            font-weight: 500;
            background-color: #ecf5ff;
          }

          .post-count {
            color: #909399;
            font-size: 12px;
            margin-left: 4px;
          }
        }
      }
    }
  }

  .posts-card {
    .card-header {
      display: flex;
      justify-content: space-between;
      align-items: center;

      h3 {
        margin: 0;
        font-size: 18px;
        color: #333;
      }
    }
  }

  .post-card {
    padding: 20px 0;
    border-bottom: 1px solid #f0f0f0;
    cursor: pointer;
    transition: background-color 0.3s;
    position: relative;

    &:last-child {
      border-bottom: none;
    }

    &:hover {
      background-color: #fafafa;
      margin: 0 -20px;
      padding: 20px;
      border-radius: 4px;
    }

    .post-top-badge {
      position: absolute;
      top: 10px;
      right: 0;
    }

    .post-header {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      margin-bottom: 12px;

      .post-title {
        margin: 0;
        font-size: 18px;
        color: #333;
        font-weight: 500;
        flex: 1;

        .top-icon {
          color: #f56c6c;
          margin-right: 4px;
        }

        &:hover {
          color: #409EFF;
        }
      }

      .post-category {
        margin-left: 12px;
        flex-shrink: 0;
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
      display: flex;
      justify-content: space-between;
      align-items: center;

      .post-author {
        display: flex;
        align-items: center;
        gap: 8px;
        cursor: pointer;

        .author-name {
          color: #606266;
          font-size: 14px;
        }
      }

      .post-stats {
        display: flex;
        gap: 16px;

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

  .user-card {
    .user-info-section {
      display: flex;
      align-items: center;
      gap: 16px;

      .user-details {
        .user-name {
          font-size: 16px;
          font-weight: 600;
          color: #333;
        }

        .user-role {
          font-size: 12px;
          color: #909399;
          margin-top: 4px;
        }
      }
    }

    .user-stats {
      display: flex;
      justify-content: space-around;

      .stat-item {
        text-align: center;
        cursor: pointer;

        .stat-value {
          font-size: 24px;
          font-weight: 600;
          color: #409EFF;
        }

        .stat-label {
          font-size: 13px;
          color: #909399;
          margin-top: 4px;
        }
      }
    }
  }

  .welcome-card {
    p {
      color: #606266;
      margin-bottom: 20px;
    }

    .welcome-actions {
      display: flex;
      gap: 12px;
    }
  }

  .hot-topics-card {
    margin-top: 20px;

    .hot-topics-list {
      .topic-item {
        padding: 10px 0;
        display: flex;
        align-items: center;
        gap: 12px;
        cursor: pointer;

        &:hover {
          .topic-title {
            color: #409EFF;
          }
        }

        .topic-rank {
          width: 24px;
          height: 24px;
          border-radius: 4px;
          display: flex;
          align-items: center;
          justify-content: center;
          font-size: 14px;
          font-weight: 600;
          background-color: #f0f0f0;
          color: #909399;

          &.rank-1 {
            background-color: #ffd700;
            color: #fff;
          }

          &.rank-2 {
            background-color: #c0c0c0;
            color: #fff;
          }

          &.rank-3 {
            background-color: #cd7f32;
            color: #fff;
          }
        }

        .topic-title {
          flex: 1;
          color: #333;
          font-size: 14px;
          transition: color 0.3s;
        }
      }
    }
  }

  .loading-container,
  .empty-container {
    display: flex;
    justify-content: center;
    align-items: center;
    min-height: 200px;
  }
}
</style>
