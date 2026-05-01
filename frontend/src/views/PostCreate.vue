<template>
  <div class="post-create-container">
    <el-card class="create-card">
      <template #header>
        <h2>发布新帖子</h2>
      </template>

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
              :before-upload="beforeCoverUpload"
              :show-file-list="false"
              :data="uploadData"
              accept="image/jpeg,image/png,image/gif,image/webp"
              :disabled="uploadingCover"
            >
              <div class="upload-placeholder">
                <el-icon v-if="!uploadingCover" :size="40"><Plus /></el-icon>
                <el-icon v-else class="is-loading" :size="40"><Loading /></el-icon>
                <div class="upload-text">{{ uploadingCover ? '上传中...' : '点击上传封面图片' }}</div>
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
            :data="uploadData"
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
          </el-radio-group>
        </el-form-item>

        <el-form-item>
          <el-button type="primary" :loading="submitting" @click="handleSubmit">
            {{ postForm.status === 'published' ? '发布帖子' : '保存草稿' }}
          </el-button>
          <el-button @click="handleCancel">取消</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup>
import { ref, computed, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { ElMessage } from 'element-plus'
import { postApi } from '../api/post'
import { uploadApi } from '../api/upload'

const router = useRouter()

const postFormRef = ref(null)
const submitting = ref(false)
const editMode = ref('edit')
const uploadingCover = ref(false)

const uploadConfig = ref(null)
const uploadAction = ref('/api/upload/image')
const uploadHeaders = ref({
  Authorization: `Bearer ${localStorage.getItem('token') || ''}`
})
const uploadData = ref({})

const imageFileList = ref([])

const postForm = reactive({
  title: '',
  content: '',
  cover_image: '',
  images: [],
  status: 'published'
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

async function beforeCoverUpload(file) {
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

  uploadingCover.value = true

  if (uploadConfig.value?.storage_type === 'qiniu' && uploadConfig.value?.qiniu) {
    try {
      const result = await uploadApi.uploadToQiniu(
        file,
        uploadConfig.value.qiniu.up_token,
        uploadConfig.value.qiniu.domain
      )
      uploadingCover.value = false
      postForm.cover_image = result.url
      ElMessage.success('封面图片上传成功')
      return false
    } catch (error) {
      uploadingCover.value = false
      console.error('封面图片上传失败:', error)
      ElMessage.error('封面图片上传失败')
      return false
    }
  }

  return true
}

function handleCoverUploadSuccess(response) {
  uploadingCover.value = false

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
  uploadingCover.value = false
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
    const data = {
      title: postForm.title,
      content: postForm.content,
      status: postForm.status
    }

    if (postForm.cover_image) {
      data.cover_image = postForm.cover_image
    }

    if (postForm.images.length > 0) {
      data.images = postForm.images
    }

    const res = await postApi.create(data)
    ElMessage.success(postForm.status === 'published' ? '发布成功' : '保存成功')
    router.push(postForm.status === 'published' ? `/post/${res.data.post_id}` : '/my/posts')
  } catch (error) {
    console.error('发布帖子失败:', error)
  } finally {
    submitting.value = false
  }
}

function handleCancel() {
  router.push('/home')
}

onMounted(() => {
  initUploadConfig()
})
</script>

<style lang="scss" scoped>
.post-create-container {
  max-width: 900px;
  margin: 0 auto;

  .create-card {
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

          .is-loading {
            animation: rotating 1.5s linear infinite;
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

@keyframes rotating {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}
</style>
