<template>
  <div class="my-posts-container">
    <el-card class="header-card">
      <div class="header-content">
        <h2>我的帖子</h2>
        <el-button type="primary" @click="goToCreatePost">
          <el-icon><Plus /></el-icon>
          发布新帖
        </el-button>
      </div>

      <div class="filter-tabs">
        <el-tabs v-model="activeTab" @tab-change="handleTabChange">
          <el-tab-pane label="全部" name="all" />
          <el-tab-pane label="已发布" name="published" />
          <el-tab-pane label="草稿" name="draft" />
          <el-tab-pane label="已下架" name="archived" />
        </el-tabs>
      </div>
    </el-card>

    <el-card class="posts-card" style="margin-top: 20px">
      <div v-if="loading" class="loading-container">
        <el-icon class="is-loading" :size="32">
          <Loading />
        </el-icon>
      </div>

      <div v-else-if="posts.length === 0" class="empty-container">
        <el-empty :description="getEmptyDescription">
          <template #action>
            <el-button type="primary" @click="goToCreatePost">发布第一篇帖子</el-button>
          </template>
        </el-empty>
      </div>

      <div v-else>
        <div
          v-for="post in posts"
          :key="post.id"
          class="post-item"
        >
          <div class="post-info" @click="goToPostDetail(post.id)">
            <div class="post-header">
              <h4 class="post-title">{{ post.title }}</h4>
              <span class="status-badge" :class="post.status">
                {{ getStatusText(post.status) }}
              </span>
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
              <span class="stat-item update-time" v-if="post.updated_at !== post.created_at">
                <el-icon><Edit /></el-icon>
                更新于 {{ formatTime(post.updated_at) }}
              </span>
            </div>
          </div>

          <div class="post-actions">
            <el-button
              v-if="post.status === 'published'"
              type="primary"
              link
              size="small"
              @click="handleView(post)"
            >
              查看
            </el-button>
            <el-button
              type="primary"
              link
              size="small"
              @click="handleEdit(post)"
            >
              编辑
            </el-button>
            <el-dropdown
              v-if="post.status === 'published'"
              @command="handleCommand"
            >
              <el-button link size="small">
                更多
                <el-icon class="el-icon--right"><ArrowDown /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item :command="{ action: 'archive', post }">
                    下架帖子
                  </el-dropdown-item>
                  <el-dropdown-item :command="{ action: 'delete', post }" divided>
                    <span style="color: #f56c6c">删除帖子</span>
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
            <el-dropdown
              v-else-if="post.status === 'draft'"
              @command="handleCommand"
            >
              <el-button link size="small">
                更多
                <el-icon class="el-icon--right"><ArrowDown /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item :command="{ action: 'publish', post }">
                    发布草稿
                  </el-dropdown-item>
                  <el-dropdown-item :command="{ action: 'delete', post }" divided>
                    <span style="color: #f56c6c">删除草稿</span>
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
            <el-dropdown
              v-else-if="post.status === 'archived'"
              @command="handleCommand"
            >
              <el-button link size="small">
                更多
                <el-icon class="el-icon--right"><ArrowDown /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-item :command="{ action: 'restore', post }">
                  恢复发布
                </el-dropdown-item>
                <el-dropdown-item :command="{ action: 'delete', post }" divided>
                  <span style="color: #f56c6c">删除帖子</span>
                </el-dropdown-item>
              </template>
            </el-dropdown>
          </div>
        </div>

        <el-pagination
          v-model:current-page="page"
          :page-size="pageSize"
          :total="total"
          layout="total, prev, pager, next"
          @current-change="fetchPosts"
          class="pagination"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import dayjs from 'dayjs'
import { useUserStore } from '../stores/user'
import { postApi } from '../api/post'

const router = useRouter()
const userStore = useUserStore()

const loading = ref(false)
const posts = ref([])
const activeTab = ref('all')
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)

const getEmptyDescription = computed(() => {
  const descriptions = {
    all: '暂无帖子，快去发布吧！',
    published: '暂无已发布的帖子',
    draft: '暂无草稿',
    archived: '暂无已下架的帖子'
  }
  return descriptions[activeTab.value] || '暂无帖子'
})

function getStatusText(status) {
  const statusMap = {
    published: '已发布',
    draft: '草稿',
    archived: '已下架',
    deleted: '已删除'
  }
  return statusMap[status] || status
}

async function fetchPosts() {
  if (!userStore.isLoggedIn) return

  loading.value = true
  try {
    const params = {
      page: page.value,
      page_size: pageSize.value,
      user_id: userStore.userInfo?.id
    }

    if (activeTab.value !== 'all') {
      params.status = activeTab.value
    }

    const res = await postApi.getList(params)
    if (res.code === 200) {
      posts.value = res.data.list || []
      total.value = res.data.total || 0
    }
  } catch (error) {
    console.error('获取帖子列表失败:', error)
  } finally {
    loading.value = false
  }
}

function handleTabChange() {
  page.value = 1
  fetchPosts()
}

function formatTime(time) {
  if (!time) return ''
  return dayjs(time).format('YYYY-MM-DD HH:mm')
}

function goToCreatePost() {
  router.push('/post/create')
}

function goToPostDetail(postId) {
  router.push(`/post/${postId}`)
}

function handleView(post) {
  router.push(`/post/${post.id}`)
}

function handleEdit(post) {
  router.push(`/post/edit/${post.id}`)
}

async function handleCommand({ action, post }) {
  switch (action) {
    case 'archive':
      await handleArchivePost(post)
      break
    case 'restore':
      await handleRestorePost(post)
      break
    case 'publish':
      await handlePublishDraft(post)
      break
    case 'delete':
      await handleDeletePost(post)
      break
  }
}

async function handleArchivePost(post) {
  try {
    await ElMessageBox.confirm(
      `确定要下架帖子「${post.title}」吗？下架后将不再公开显示。`,
      '提示',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    const res = await postApi.update(post.id, { status: 'archived' })
    if (res.code === 200) {
      ElMessage.success('下架成功')
      fetchPosts()
    } else {
      ElMessage.error(res.message || '操作失败')
    }
  } catch (error) {
    if (error !== 'cancel') {
      console.error('下架帖子失败:', error)
    }
  }
}

async function handleRestorePost(post) {
  try {
    const res = await postApi.update(post.id, { status: 'published' })
    if (res.code === 200) {
      ElMessage.success('恢复成功')
      fetchPosts()
    } else {
      ElMessage.error(res.message || '操作失败')
    }
  } catch (error) {
    console.error('恢复帖子失败:', error)
  }
}

async function handlePublishDraft(post) {
  try {
    await ElMessageBox.confirm(
      `确定要发布草稿「${post.title}」吗？`,
      '提示',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'info'
      }
    )

    const res = await postApi.update(post.id, { status: 'published' })
    if (res.code === 200) {
      ElMessage.success('发布成功')
      fetchPosts()
    } else {
      ElMessage.error(res.message || '操作失败')
    }
  } catch (error) {
    if (error !== 'cancel') {
      console.error('发布草稿失败:', error)
    }
  }
}

async function handleDeletePost(post) {
  try {
    await ElMessageBox.confirm(
      `确定要删除帖子「${post.title}」吗？此操作不可恢复。`,
      '提示',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    const res = await postApi.delete(post.id)
    if (res.code === 200) {
      ElMessage.success('删除成功')
      fetchPosts()
    } else {
      ElMessage.error(res.message || '操作失败')
    }
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除帖子失败:', error)
    }
  }
}

onMounted(() => {
  fetchPosts()
})
</script>

<style lang="scss" scoped>
.my-posts-container {
  max-width: 900px;
  margin: 0 auto;

  .header-card {
    .header-content {
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-bottom: 16px;

      h2 {
        margin: 0;
        font-size: 20px;
        color: #333;
      }
    }

    .filter-tabs {
      margin-top: 16px;

      :deep(.el-tabs__header) {
        margin-bottom: 0;
      }
    }
  }

  .posts-card {
    .post-item {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      padding: 20px 0;
      border-bottom: 1px solid #f0f0f0;

      &:last-child {
        border-bottom: none;
      }

      .post-info {
        flex: 1;
        cursor: pointer;

        .post-header {
          display: flex;
          align-items: center;
          gap: 12px;
          margin-bottom: 12px;

          .post-title {
            margin: 0;
            font-size: 18px;
            color: #333;
            font-weight: 500;

            &:hover {
              color: #409EFF;
            }
          }

          .status-badge {
            padding: 2px 8px;
            border-radius: 4px;
            font-size: 12px;

            &.published {
              background-color: #f0f9eb;
              color: #67c23a;
            }

            &.draft {
              background-color: #fdf6ec;
              color: #e6a23c;
            }

            &.archived {
              background-color: #f4f4f5;
              color: #909399;
            }
          }
        }

        .post-stats {
          display: flex;
          align-items: center;
          gap: 20px;
          font-size: 13px;

          .stat-item {
            display: flex;
            align-items: center;
            gap: 4px;
            color: #909399;

            &.update-time {
              color: #c0c4cc;
            }
          }
        }
      }

      .post-actions {
        display: flex;
        gap: 8px;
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
