<template>
  <div class="user-profile-container">
    <el-row :gutter="20">
      <el-col :span="8">
        <el-card class="info-card">
          <template #header>
            <h3>个人信息</h3>
          </template>

          <div class="avatar-section" v-if="!editing">
            <el-avatar :size="100" :src="userInfo?.avatar">
              <el-icon :size="48"><User /></el-icon>
            </el-avatar>
            <div class="user-basic-info">
              <div class="user-name">{{ userInfo?.nickname || userInfo?.username }}</div>
              <div class="user-role" :class="userInfo?.role">
                {{ userInfo?.role === 'admin' ? '管理员' : '普通用户' }}
              </div>
            </div>
          </div>

          <el-divider />

          <el-form
            v-if="editing"
            ref="formRef"
            :model="editForm"
            :rules="editRules"
            label-position="top"
          >
            <el-form-item label="头像" prop="avatar">
              <div class="avatar-upload-section">
                <el-upload
                  class="avatar-uploader"
                  :action="uploadAction"
                  :headers="uploadHeaders"
                  :show-file-list="false"
                  :on-success="handleAvatarUploadSuccess"
                  :on-error="handleUploadError"
                  :before-upload="beforeAvatarUpload"
                  accept="image/jpeg,image/png,image/gif,image/webp"
                >
                  <el-avatar :size="100" :src="editForm.avatar || userInfo?.avatar">
                    <el-icon :size="48"><User /></el-icon>
                  </el-avatar>
                </el-upload>
                <div class="avatar-hint">点击头像可更换图片</div>
              </div>
            </el-form-item>

            <el-form-item label="昵称" prop="nickname">
              <el-input v-model="editForm.nickname" placeholder="请输入昵称" maxlength="50" show-word-limit />
            </el-form-item>

            <el-form-item label="个人简介" prop="bio">
              <el-input
                v-model="editForm.bio"
                type="textarea"
                :rows="4"
                placeholder="介绍一下自己..."
                maxlength="500"
                show-word-limit
              />
            </el-form-item>
          </el-form>

          <div v-else class="info-list">
            <div class="info-item">
              <span class="label">用户名</span>
              <span class="value">{{ userInfo?.username }}</span>
            </div>
            <div class="info-item">
              <span class="label">邮箱</span>
              <span class="value">{{ userInfo?.email }}</span>
            </div>
            <div class="info-item">
              <span class="label">昵称</span>
              <span class="value">{{ userInfo?.nickname || '未设置' }}</span>
            </div>
            <div class="info-item">
              <span class="label">个人简介</span>
              <span class="value bio">{{ userInfo?.bio || '暂无简介' }}</span>
            </div>
            <div class="info-item">
              <span class="label">注册时间</span>
              <span class="value">{{ formatTime(userInfo?.created_at) }}</span>
            </div>
          </div>

          <el-divider />

          <div class="action-buttons">
            <el-button
              v-if="!editing"
              type="primary"
              @click="startEdit"
              style="width: 100%"
            >
              <el-icon><Edit /></el-icon>
              编辑信息
            </el-button>

            <template v-else>
              <el-button type="primary" :loading="submitting" @click="handleSave">
                保存修改
              </el-button>
              <el-button @click="cancelEdit">取消</el-button>
            </template>
          </div>
        </el-card>
      </el-col>

      <el-col :span="16">
        <el-card class="stats-card">
          <template #header>
            <div class="card-header">
              <h3>统计信息</h3>
            </div>
          </template>

          <el-row :gutter="20">
            <el-col :span="8">
              <div class="stat-item" @click="goToMyPosts">
                <div class="stat-value">{{ postCount.published }}</div>
                <div class="stat-label">发布帖子</div>
              </div>
            </el-col>
            <el-col :span="8">
              <div class="stat-item">
                <div class="stat-value">{{ postCount.draft }}</div>
                <div class="stat-label">草稿</div>
              </div>
            </el-col>
            <el-col :span="8">
              <div class="stat-item">
                <div class="stat-value">{{ postCount.total }}</div>
                <div class="stat-label">总计</div>
              </div>
            </el-col>
          </el-row>
        </el-card>

        <el-card class="recent-posts-card" style="margin-top: 20px">
          <template #header>
            <div class="card-header">
              <h3>最近发布的帖子</h3>
              <el-button type="text" @click="goToMyPosts">查看全部</el-button>
            </div>
          </template>

          <div v-if="loadingPosts" class="loading-container">
            <el-icon class="is-loading" :size="24">
              <Loading />
            </el-icon>
          </div>

          <div v-else-if="recentPosts.length === 0" class="empty-container">
            <el-empty description="暂无帖子">
              <template #action>
                <el-button type="primary" @click="goToCreatePost">发布第一篇帖子</el-button>
              </template>
            </el-empty>
          </div>

          <div v-else class="posts-list">
            <div
              v-for="post in recentPosts"
              :key="post.id"
              class="post-item"
              @click="goToPostDetail(post.id)"
            >
              <div class="post-info">
                <h4 class="post-title">{{ post.title }}</h4>
                <div class="post-meta">
                  <span class="status-badge" :class="post.status">
                    {{ getStatusText(post.status) }}
                  </span>
                  <span class="stat">
                    <el-icon><View /></el-icon>
                    {{ post.view_count }}
                  </span>
                  <span class="stat">
                    <el-icon><ChatDotRound /></el-icon>
                    {{ post.comment_count }}
                  </span>
                  <span class="stat">
                    <el-icon><Star /></el-icon>
                    {{ post.like_count }}
                  </span>
                  <span class="time">{{ formatTime(post.created_at) }}</span>
                </div>
              </div>

              <div class="post-actions" @click.stop>
                <el-button type="primary" link size="small" @click="goToEditPost(post.id)">
                  编辑
                </el-button>
                <el-button type="danger" link size="small" @click="handleDeletePost(post)">
                  删除
                </el-button>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import dayjs from 'dayjs'
import { useUserStore } from '../stores/user'
import { userApi } from '../api/user'
import { postApi } from '../api/post'
import { uploadApi } from '../api/upload'

const router = useRouter()
const userStore = useUserStore()

const formRef = ref(null)
const editing = ref(false)
const submitting = ref(false)
const loadingPosts = ref(false)

const uploadConfig = ref(null)
const uploadAction = ref('/api/upload/image')
const uploadHeaders = ref({
  Authorization: `Bearer ${localStorage.getItem('token') || ''}`
})
const uploadData = ref({})

const userInfo = ref(null)
const postCount = ref({
  total: 0,
  published: 0,
  draft: 0,
  archived: 0
})
const recentPosts = ref([])

const editForm = reactive({
  nickname: '',
  avatar: '',
  bio: ''
})

const editRules = {
  nickname: [
    { max: 50, message: '昵称最多50个字符', trigger: 'blur' }
  ],
  bio: [
    { max: 500, message: '简介最多500个字符', trigger: 'blur' }
  ]
}

async function initUploadConfig() {
  try {
    const config = await uploadApi.getUploadConfig()
    uploadConfig.value = config

    if (config.storage_type === 'qiniu' && config.qiniu) {
      uploadAction.value = 'https://upload.qiniup.com'
      uploadHeaders.value = {}
      uploadData.value = {
        token: config.qiniu.up_token
      }
    } else {
      uploadAction.value = '/api/upload/image'
      uploadHeaders.value = {
        Authorization: `Bearer ${localStorage.getItem('token') || ''}`
      }
      uploadData.value = {}
    }
  } catch (error) {
    console.error('获取上传配置失败:', error)
    uploadAction.value = '/api/upload/image'
    uploadHeaders.value = {
      Authorization: `Bearer ${localStorage.getItem('token') || ''}`
    }
  }
}

async function fetchUserInfo() {
  try {
    const res = await userApi.getCurrentUser()
    if (res.code === 200) {
      userInfo.value = res.data
    }
  } catch (error) {
    console.error('获取用户信息失败:', error)
  }
}

async function fetchPostCount() {
  try {
    const res = await postApi.getCount()
    if (res.code === 200) {
      postCount.value = res.data
    }
  } catch (error) {
    console.error('获取帖子数量失败:', error)
  }
}

async function fetchRecentPosts() {
  loadingPosts.value = true
  try {
    const res = await postApi.getList({
      page: 1,
      page_size: 5,
      user_id: userStore.userInfo?.id
    })
    if (res.code === 200) {
      recentPosts.value = res.data.list || []
    }
  } catch (error) {
    console.error('获取帖子列表失败:', error)
  } finally {
    loadingPosts.value = false
  }
}

function startEdit() {
  editing.value = true
  editForm.nickname = userInfo.value?.nickname || ''
  editForm.avatar = userInfo.value?.avatar || ''
  editForm.bio = userInfo.value?.bio || ''
}

function cancelEdit() {
  editing.value = false
}

function beforeAvatarUpload(file) {
  const allowedTypes = ['image/jpeg', 'image/png', 'image/gif', 'image/webp']
  if (!allowedTypes.includes(file.type)) {
    ElMessage.error('只能上传 JPG、PNG、GIF、WEBP 格式的图片')
    return false
  }

  const maxSize = 10 * 1024 * 1024
  if (file.size > maxSize) {
    ElMessage.error('头像大小不能超过 10MB')
    return false
  }

  if (uploadConfig.value?.storage_type === 'qiniu' && uploadConfig.value?.qiniu) {
    uploadData.value = {
      token: uploadConfig.value.qiniu.up_token
    }
  }

  return true
}

function handleAvatarUploadSuccess(response) {
  if (uploadConfig.value?.storage_type === 'qiniu') {
    if (response.key && uploadConfig.value.qiniu?.domain) {
      const url = uploadApi.buildQiniuUrl(uploadConfig.value.qiniu.domain, response.key)
      editForm.avatar = url
      ElMessage.success('头像上传成功')
    } else if (response.error) {
      ElMessage.error(response.error || '头像上传失败')
    } else {
      ElMessage.error('头像上传失败')
    }
  } else {
    if (response.code === 200) {
      editForm.avatar = response.data.url
      ElMessage.success('头像上传成功')
    } else {
      ElMessage.error(response.message || '头像上传失败')
    }
  }
}

function handleUploadError(error) {
  console.error('上传失败:', error)
  ElMessage.error('图片上传失败')
}

async function handleSave() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  submitting.value = true
  try {
    const data = {}
    if (editForm.nickname) data.nickname = editForm.nickname
    if (editForm.avatar) data.avatar = editForm.avatar
    if (editForm.bio !== undefined) data.bio = editForm.bio

    const res = await userApi.update(data)
    if (res.code === 200) {
      ElMessage.success('保存成功')
      await fetchUserInfo()
      await userStore.fetchCurrentUser()
      editing.value = false
    } else {
      ElMessage.error(res.message || '保存失败')
    }
  } catch (error) {
    console.error('保存失败:', error)
    ElMessage.error('保存失败')
  } finally {
    submitting.value = false
  }
}

function getStatusText(status) {
  const statusMap = {
    published: '已发布',
    draft: '草稿',
    archived: '已下架',
    deleted: '已删除'
  }
  return statusMap[status] || status
}

function formatTime(time) {
  if (!time) return ''
  return dayjs(time).format('YYYY-MM-DD HH:mm')
}

function goToMyPosts() {
  router.push('/my/posts')
}

function goToCreatePost() {
  router.push('/post/create')
}

function goToPostDetail(postId) {
  router.push(`/post/${postId}`)
}

function goToEditPost(postId) {
  router.push(`/post/edit/${postId}`)
}

async function handleDeletePost(post) {
  try {
    await ElMessageBox.confirm(
      `确定要删除帖子「${post.title}」吗？`,
      '提示',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await postApi.delete(post.id)
    ElMessage.success('删除成功')
    fetchRecentPosts()
    fetchPostCount()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除帖子失败:', error)
    }
  }
}

onMounted(() => {
  initUploadConfig()
  fetchUserInfo()
  fetchPostCount()
  fetchRecentPosts()
})
</script>

<style lang="scss" scoped>
.user-profile-container {
  .info-card {
    h3 {
      margin: 0;
      font-size: 18px;
      color: #333;
    }

    .avatar-section {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 12px;
      padding: 20px 0;

      .user-basic-info {
        text-align: center;

        .user-name {
          font-size: 18px;
          font-weight: 600;
          color: #333;
        }

        .user-role {
          font-size: 12px;
          padding: 2px 8px;
          border-radius: 4px;
          margin-top: 8px;
          display: inline-block;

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
    }

    .info-list {
      .info-item {
        display: flex;
        flex-direction: column;
        gap: 4px;
        padding: 12px 0;
        border-bottom: 1px solid #f0f0f0;

        &:last-child {
          border-bottom: none;
        }

        .label {
          font-size: 13px;
          color: #909399;
        }

        .value {
          font-size: 14px;
          color: #333;

          &.bio {
            line-height: 1.6;
            white-space: pre-wrap;
          }
        }
      }
    }

    .avatar-upload-section {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 8px;

      .avatar-uploader {
        :deep(.el-upload) {
          cursor: pointer;
        }

        :deep(.el-avatar) {
          transition: all 0.3s;

          &:hover {
            opacity: 0.8;
            box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
          }
        }
      }

      .avatar-hint {
        font-size: 12px;
        color: #909399;
      }
    }

    .action-buttons {
      display: flex;
      gap: 8px;
      justify-content: flex-end;
    }
  }

  .stats-card,
  .recent-posts-card {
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

    .stat-item {
      text-align: center;
      padding: 20px;
      cursor: pointer;
      transition: background-color 0.3s;
      border-radius: 8px;

      &:hover {
        background-color: #fafafa;
      }

      .stat-value {
        font-size: 32px;
        font-weight: 600;
        color: #409EFF;
      }

      .stat-label {
        font-size: 14px;
        color: #909399;
        margin-top: 8px;
      }
    }
  }

  .recent-posts-card {
    .posts-list {
      .post-item {
        display: flex;
        justify-content: space-between;
        align-items: flex-start;
        padding: 16px 0;
        border-bottom: 1px solid #f0f0f0;
        cursor: pointer;
        transition: background-color 0.3s;

        &:last-child {
          border-bottom: none;
        }

        &:hover {
          background-color: #fafafa;
          margin: 0 -20px;
          padding: 16px 20px;
          border-radius: 4px;
        }

        .post-info {
          flex: 1;

          .post-title {
            margin: 0 0 8px 0;
            font-size: 16px;
            color: #333;
            font-weight: 500;

            &:hover {
              color: #409EFF;
            }
          }

          .post-meta {
            display: flex;
            align-items: center;
            gap: 16px;
            font-size: 13px;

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

            .stat {
              display: flex;
              align-items: center;
              gap: 4px;
              color: #909399;
            }

            .time {
              color: #c0c4cc;
            }
          }
        }

        .post-actions {
          display: flex;
          gap: 8px;
        }
      }
    }
  }

  .loading-container,
  .empty-container {
    padding: 40px 0;
    text-align: center;
  }
}
</style>
