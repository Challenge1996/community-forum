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
import { ref, computed, reactive, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { ElMessage, ElMessageBox } from 'element-plus'
import { postApi } from '../api/post'
import { useUserStore } from '../stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const postFormRef = ref(null)
const loading = ref(true)
const submitting = ref(false)
const editMode = ref('edit')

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
  } catch (error) {
    console.error('获取帖子详情失败:', error)
    ElMessage.error('获取帖子详情失败')
    router.push('/home')
  } finally {
    loading.value = false
  }
}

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
      const validImages = postForm.images.filter(img => img.trim())
      data.images = validImages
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
    fetchPost()
  },
  { immediate: true }
)

onMounted(() => {
  fetchPost()
})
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
