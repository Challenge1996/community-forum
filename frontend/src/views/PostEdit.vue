<template>
  <div class="post-edit-container">
    <el-card class="edit-card">
      <template #header>
        <h2>编辑帖子</h2>
      </template>

      <div v-if="loading" class="loading-container">
        <el-skeleton :rows="8" animated />
      </div>

      <template v-else>
        <el-form
          ref="postFormRef"
          :model="postForm"
          :rules="postRules"
          label-position="top"
        >
          <el-form-item label="帖子标题" prop="title">
            <el-input
              v-model="postForm.title"
              placeholder="请输入帖子标题"
              maxlength="200"
              show-word-limit
            />
          </el-form-item>

          <el-form-item label="封面图片 (选填)">
            <div class="cover-image-section">
              <div v-if="postForm.cover_image" class="cover-preview">
                <img :src="postForm.cover_image" alt="封面预览" class="cover-img" />
                <el-button
                  type="danger"
                  :icon="Delete"
                  circle
                  class="delete-cover-btn"
                  @click="removeCoverImage"
                />
              </div>
              <el-upload
                v-else
                class="cover-uploader"
                :action="uploadAction"
                :headers="uploadHeaders"
                :on-success="handleCoverUploadSuccess"
                :on-error="handleUploadError"
                :before-upload="beforeImageUpload"
                :show-file-list="false"
                accept="image/jpeg,image/png,image/gif,image/webp"
              >
                <div class="upload-placeholder">
                  <el-icon :size="40"><Plus /></el-icon>
                  <div class="upload-text">点击上传封面图片</div>
                  <div class="upload-hint">支持 JPG、PNG、GIF、WEBP 格式，最大 10MB</div>
                </div>
              </el-upload>
            </div>
          </el-form-item>

          <el-form-item label="帖子内容" prop="content">
            <el-tabs v-model="editMode">
              <el-tab-pane label="编辑" name="edit">
                <el-input
                  v-model="postForm.content"
                  type="textarea"
                  :rows="15"
                  placeholder="请输入帖子内容，支持 Markdown 格式"
                  @input="updatePreview"
                />
              </el-tab-pane>
              <el-tab-pane label="预览" name="preview">
                <div class="markdown-preview">
                  <div class="markdown-content" v-html="renderedContent"></div>
                </div>
              </el-tab-pane>
            </el-tabs>
          </el-form-item>

          <el-form-item label="图片列表 (选填)">
            <el-upload
              class="images-uploader"
              :action="uploadAction"
              :headers="uploadHeaders"
              :on-success="handleImagesUploadSuccess"
              :on-error="handleUploadError"
              :before-upload="beforeImageUpload"
              :file-list="imageFileList"
              :on-remove="handleImageRemove"
              list-type="picture-card"
              multiple
              :limit="9"
              accept="image/jpeg,image/png,image/gif,image/webp"
            >
              <el-icon :size="24"><Plus /></el-icon>
              <template #tip>
                <div class="el-upload__tip">
                  支持 JPG、PNG、GIF、WEBP 格式，单张最大 10MB，最多 9 张
                </div>
              </template>
            </el-upload>
          </el-form-item>

          <el-form-item label="发布状态" prop="status">
            <el-radio-group v-model="postForm.status">
              <el-radio value="published">立即发布</el-radio>
              <el-radio value="draft">保存草稿</el-radio>
              <el-radio value="archived">下架</el-radio>
            </el-radio-group>
          </el-form-item>

          <el-form-item>
            <el-button type="primary" :loading="submitting" @click="handleSubmit">
              保存修改
            </el-button>
            <el-button @click="handleCancel">取消</el-button>
          </el-form-item>
        </el-form>
      </template>
    </el-card>
  </div>
</template>

<script setup>
import { ref, computed, reactive, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { ElMessage } from 'element-plus'
import { postApi } from '../api/post'
import { uploadApi } from '../api/upload'
import { useUserStore } from '../stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const postFormRef = ref(null)
const loading = ref(true)
const submitting = ref(false)
const editMode = ref('edit')

const uploadConfig = ref(null)
const uploadAction = ref('/api/upload/image')
const uploadHeaders = ref({
  Authorization: `Bearer ${localStorage.getItem('token') || ''}`
})
const uploadData = ref({})

const imageFileList = ref([])

const postForm = reactive({
  id: null,
  title: '',
  content: '',
  cover_image: '',
  images: [],
  status: 'published',
  user_id: null
})

const postRules = {
  title: [
    { required: true, message: '请输入帖子标题', trigger: 'blur' },
    { min: 1, max: 200, message: '标题长度为 1-200 个字符', trigger: 'blur' }
  ],
  content: [
    { required: true, message: '请输入帖子内容', trigger: 'blur' }
  ]
}

const renderedContent = computed(() => {
  if (!postForm.content) return '<p class="empty-preview">暂无内容预览</p>'
  const rawHtml = marked.parse(postForm.content)
  return DOMPurify.sanitize(rawHtml)
})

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

async function fetchPost() {
  loading.value = true
  try {
    const postId = route.params.id
    const res = await postApi.getDetail(postId)
    const post = res.data || {}

    if (post.user_id !== userStore.userInfo?.id && !userStore.isAdmin) {
      ElMessage.error('无权编辑此帖子')
      router.push('/home')
      return
    }

    postForm.id = post.id
    postForm.title = post.title
    postForm.content = post.content
    postForm.cover_image = post.cover_image || ''
    postForm.images = post.images || []
    postForm.status = post.status
    postForm.user_id = post.user_id

    imageFileList.value = postForm.images.map((url, index) => ({
      name: `image-${index}`,
      url: url,
      status: 'success'
    }))
  } catch (error) {
    console.error('获取帖子详情失败:', error)
    ElMessage.error('获取帖子详情失败')
    router.push('/home')
  } finally {
    loading.value = false
  }
}

function updatePreview() {
}

function beforeImageUpload(file) {
  const allowedTypes = ['image/jpeg', 'image/png', 'image/gif', 'image/webp']
  if (!allowedTypes.includes(file.type)) {
    ElMessage.error('只能上传 JPG、PNG、GIF、WEBP 格式的图片')
    return false
  }

  const maxSize = 10 * 1024 * 1024
  if (file.size > maxSize) {
    ElMessage.error('图片大小不能超过 10MB')
    return false
  }

  if (uploadConfig.value?.storage_type === 'qiniu' && uploadConfig.value?.qiniu) {
    uploadData.value = {
      token: uploadConfig.value.qiniu.up_token
    }
  }

  return true
}

function handleCoverUploadSuccess(response) {
  if (uploadConfig.value?.storage_type === 'qiniu') {
    if (response.key && uploadConfig.value.qiniu?.domain) {
      const url = uploadApi.buildQiniuUrl(uploadConfig.value.qiniu.domain, response.key)
      postForm.cover_image = url
      ElMessage.success('封面图片上传成功')
    } else if (response.error) {
      ElMessage.error(response.error || '封面图片上传失败')
    } else {
      ElMessage.error('封面图片上传失败')
    }
  } else {
    if (response.code === 200) {
      postForm.cover_image = response.data.url
      ElMessage.success('封面图片上传成功')
    } else {
      ElMessage.error(response.message || '封面图片上传失败')
    }
  }
}

function handleImagesUploadSuccess(response, file, fileList) {
  let url = null

  if (uploadConfig.value?.storage_type === 'qiniu') {
    if (response.key && uploadConfig.value.qiniu?.domain) {
      url = uploadApi.buildQiniuUrl(uploadConfig.value.qiniu.domain, response.key)
    } else if (response.error) {
      ElMessage.error(response.error || '图片上传失败')
      return
    } else {
      ElMessage.error('图片上传失败')
      return
    }
  } else {
    if (response.code === 200) {
      url = response.data.url
    } else {
      ElMessage.error(response.message || '图片上传失败')
      return
    }
  }

  if (url && !postForm.images.includes(url)) {
    postForm.images.push(url)
  }

  imageFileList.value = fileList.map((f, index) => ({
    ...f,
    url: postForm.images[index] || f.url
  }))
}

function handleImageRemove(file, fileList) {
  const index = imageFileList.value.findIndex(f => f.uid === file.uid)
  if (index !== -1 && postForm.images[index]) {
    postForm.images.splice(index, 1)
  }
  imageFileList.value = fileList
}

function handleUploadError(error) {
  console.error('上传失败:', error)
  ElMessage.error('图片上传失败')
}

function removeCoverImage() {
  postForm.cover_image = ''
}

async function handleSubmit() {
  const valid = await postFormRef.value.validate().catch(() => false)
  if (!valid) return

  submitting.value = true
  try {
    const data = {}

    if (postForm.title) {
      data.title = postForm.title
    }
    if (postForm.content) {
      data.content = postForm.content
    }
    if (postForm.cover_image) {
      data.cover_image = postForm.cover_image
    }
    if (postForm.status) {
      data.status = postForm.status
    }
    if (postForm.images.length > 0) {
      data.images = postForm.images
    }

    await postApi.update(postForm.id, data)
    ElMessage.success('保存成功')

    if (postForm.status === 'published') {
      router.push(`/post/${postForm.id}`)
    } else {
      router.push('/my/posts')
    }
  } catch (error) {
    console.error('保存失败:', error)
  } finally {
    submitting.value = false
  }
}

function handleCancel() {
  router.push(`/post/${postForm.id}`)
}

watch(
  () => route.params.id,
  () => {
    initUploadConfig()
    fetchPost()
  },
  { immediate: true }
)
</script>

<style lang="scss" scoped>
.post-edit-container {
  max-width: 900px;
  margin: 0 auto;

  .edit-card {
    h2 {
      margin: 0;
      font-size: 20px;
      color: #333;
    }

    .cover-image-section {
      .cover-preview {
        position: relative;
        display: inline-block;

        .cover-img {
          max-width: 300px;
          max-height: 200px;
          border-radius: 4px;
          object-fit: cover;
        }

        .delete-cover-btn {
          position: absolute;
          top: -12px;
          right: -12px;
        }
      }

      .cover-uploader {
        :deep(.el-upload) {
          display: block;
        }

        .upload-placeholder {
          width: 300px;
          height: 200px;
          border: 2px dashed #d9d9d9;
          border-radius: 4px;
          display: flex;
          flex-direction: column;
          align-items: center;
          justify-content: center;
          cursor: pointer;
          transition: border-color 0.3s;

          &:hover {
            border-color: #409EFF;
          }

          .upload-text {
            margin-top: 8px;
            font-size: 14px;
            color: #606266;
          }

          .upload-hint {
            margin-top: 4px;
            font-size: 12px;
            color: #909399;
          }
        }
      }
    }

    .markdown-preview {
      min-height: 300px;
      padding: 16px;
      background-color: #fafafa;
      border-radius: 4px;

      .empty-preview {
        color: #909399;
        text-align: center;
        padding: 100px 0;
      }
    }

    .images-uploader {
      :deep(.el-upload-list--picture-card) {
        .el-upload-list__item {
          width: 148px;
          height: 148px;
        }
      }

      :deep(.el-upload--picture-card) {
        width: 148px;
        height: 148px;
      }
    }
  }
}
</style>
