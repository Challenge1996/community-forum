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

        <el-form-item label="封面图片 (选填)" prop="cover_image">
          <el-input
            v-model="postForm.cover_image"
            placeholder="请输入封面图片URL"
          />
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
          <div class="images-section">
            <div v-for="(image, index) in postForm.images" :key="index" class="image-item">
              <el-input
                v-model="postForm.images[index]"
                placeholder="图片URL"
                style="flex: 1"
              />
              <el-button type="danger" :icon="Delete" circle @click="removeImage(index)" />
            </div>
            <el-button type="primary" :icon="Plus" @click="addImage">
              添加图片
            </el-button>
          </div>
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
import { ref, computed, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { ElMessage } from 'element-plus'
import { postApi } from '../api/post'

const router = useRouter()

const postFormRef = ref(null)
const submitting = ref(false)
const editMode = ref('edit')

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

function updatePreview() {
  // computed 会自动更新
}

function addImage() {
  postForm.images.push('')
}

function removeImage(index) {
  postForm.images.splice(index, 1)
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
      const validImages = postForm.images.filter(img => img.trim())
      if (validImages.length > 0) {
        data.images = validImages
      }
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

    .images-section {
      .image-item {
        display: flex;
        gap: 8px;
        margin-bottom: 8px;
      }
    }
  }
}
</style>
