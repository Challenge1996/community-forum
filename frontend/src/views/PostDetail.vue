<template>
  <div class="post-detail-container">
    <el-card v-if="loading" class="loading-card">
      <el-skeleton :rows="8" animated />
    </el-card>

    <template v-else>
      <el-card class="post-card">
        <div class="post-header">
          <div class="post-tags" v-if="post.is_top || post.category">
            <el-tag v-if="post.is_top" type="danger" effect="dark" size="small">置顶</el-tag>
            <el-tag v-if="post.category" type="info" size="small">{{ post.category.name }}</el-tag>
          </div>
          
          <h1 class="post-title">{{ post.title }}</h1>

          <div class="post-meta">
            <div class="author-info" @click="goToUserProfile(post.user_id)">
              <el-avatar :size="40" :src="post.author?.avatar">
                <el-icon><User /></el-icon>
              </el-avatar>
              <div class="author-details">
                <div class="author-name">{{ post.author?.nickname || post.author?.username }}</div>
                <div class="post-time">{{ formatTime(post.created_at) }}</div>
              </div>
            </div>

            <div class="post-actions" v-if="canEdit">
              <el-button 
                v-if="userStore.isAdmin" 
                :type="post.is_top ? 'warning' : 'default'" 
                size="small" 
                @click="handleToggleTop"
              >
                <el-icon><Top /></el-icon>
                {{ post.is_top ? '取消置顶' : '置顶' }}
              </el-button>
              <el-button type="primary" size="small" @click="goToEditPost">
                <el-icon><Edit /></el-icon>
                编辑
              </el-button>
              <el-button type="danger" size="small" @click="handleDeletePost">
                <el-icon><Delete /></el-icon>
                删除
              </el-button>
            </div>
          </div>
        </div>

        <el-divider />

        <div class="post-content">
          <div class="markdown-content" v-html="renderedContent"></div>
        </div>

        <el-divider />

        <div class="post-footer">
          <div class="post-stats">
            <span class="stat-item">
              <el-icon><View /></el-icon>
              {{ post.view_count }} 浏览
            </span>
            <span 
              class="stat-item like-btn"
              :class="{ liked: post.is_liked }"
              @click="handleLike"
            >
              <el-icon>{{ post.is_liked ? 'StarFilled' : 'Star' }}</el-icon>
              {{ post.like_count }} 点赞
            </span>
            <span class="stat-item">
              <el-icon><ChatDotRound /></el-icon>
              {{ post.comment_count }} 评论
            </span>
          </div>
        </div>
      </el-card>

      <el-card class="comments-card">
        <template #header>
          <div class="comments-header">
            <h3>评论 ({{ totalComments }})</h3>
          </div>
        </template>

        <div v-if="userStore.isLoggedIn" class="comment-input-section">
          <el-input
            v-model="newComment"
            type="textarea"
            :rows="3"
            placeholder="发表你的评论..."
          />
          <div class="comment-actions">
            <el-button 
              type="primary" 
              :loading="submittingComment"
              @click="handleSubmitComment"
            >
              发表评论
            </el-button>
          </div>
        </div>

        <div v-else class="login-prompt">
          <el-empty description="登录后即可发表评论">
            <template #action>
              <el-button type="primary" @click="goToLogin">登录</el-button>
            </template>
          </el-empty>
        </div>

        <el-divider />

        <div v-if="commentsLoading" class="loading-container">
          <el-icon class="is-loading" :size="32">
            <Loading />
          </el-icon>
        </div>

        <div v-else-if="comments.length === 0" class="empty-container">
          <el-empty description="暂无评论" />
        </div>

        <div v-else class="comments-list">
          <div
            v-for="comment in comments"
            :key="comment.id"
            class="comment-item"
          >
            <div class="comment-header">
              <el-avatar :size="36" :src="comment.author?.avatar" @click="goToUserProfile(comment.user_id)">
                <el-icon><User /></el-icon>
              </el-avatar>

              <div class="comment-info">
                <div class="comment-author">
                  <span class="author-name" @click="goToUserProfile(comment.user_id)">
                    {{ comment.author?.nickname || comment.author?.username }}
                  </span>
                  <span 
                    v-if="comment.reply_to_user" 
                    class="reply-to"
                  >
                    回复 
                    <span class="reply-name">{{ comment.reply_to_user?.nickname || comment.reply_to_user?.username }}</span>
                  </span>
                </div>
                <div class="comment-time">{{ formatTime(comment.created_at) }}</div>
              </div>

              <div class="comment-actions">
                <span 
                  class="action-btn like-btn"
                  :class="{ liked: comment.is_liked }"
                  @click="handleCommentLike(comment)"
                >
                  <el-icon>{{ comment.is_liked ? 'StarFilled' : 'Star' }}</el-icon>
                  {{ comment.like_count }}
                </span>
                <span 
                  v-if="userStore.isLoggedIn" 
                  class="action-btn reply-btn"
                  @click="handleReply(comment)"
                >
                  <el-icon><ChatDotRound /></el-icon>
                  回复
                </span>
                <el-button
                  v-if="canDeleteComment(comment)"
                  type="text"
                  size="small"
                  class="delete-btn"
                  @click="handleDeleteComment(comment)"
                >
                  <el-icon><Delete /></el-icon>
                  删除
                </el-button>
              </div>
            </div>

            <div class="comment-content">{{ comment.content }}</div>

            <div v-if="replyToComment === comment" class="reply-input-section">
              <el-input
                v-model="replyContent"
                type="textarea"
                :rows="2"
                :placeholder="`回复 @${comment.author?.nickname || comment.author?.username}`"
              />
              <div class="reply-actions">
                <el-button size="small" @click="cancelReply">取消</el-button>
                <el-button type="primary" size="small" :loading="submittingReply" @click="handleSubmitReply(comment)">
                  发送
                </el-button>
              </div>
            </div>

            <div v-if="comment.replies && comment.replies.length > 0" class="replies-section">
              <div
                v-for="reply in comment.replies"
                :key="reply.id"
                class="reply-item"
              >
                <div class="reply-header">
                  <el-avatar :size="28" :src="reply.author?.avatar" @click="goToUserProfile(reply.user_id)">
                    <el-icon><User /></el-icon>
                  </el-avatar>

                  <div class="reply-info">
                    <div class="reply-author">
                      <span class="author-name" @click="goToUserProfile(reply.user_id)">
                        {{ reply.author?.nickname || reply.author?.username }}
                      </span>
                      <span v-if="reply.reply_to_user" class="reply-to">
                        回复 
                        <span class="reply-name">{{ reply.reply_to_user?.nickname || reply.reply_to_user?.username }}</span>
                      </span>
                    </div>
                    <div class="reply-time">{{ formatTime(reply.created_at) }}</div>
                  </div>

                  <div class="reply-actions">
                    <span 
                      class="action-btn like-btn"
                      :class="{ liked: reply.is_liked }"
                      @click="handleReplyLike(reply)"
                    >
                      <el-icon>{{ reply.is_liked ? 'StarFilled' : 'Star' }}</el-icon>
                      {{ reply.like_count }}
                    </span>
                    <span 
                      v-if="userStore.isLoggedIn" 
                      class="action-btn reply-btn"
                      @click="handleReplyToReply(reply, comment)"
                    >
                      <el-icon><ChatDotRound /></el-icon>
                      回复
                    </span>
                    <el-button
                      v-if="canDeleteComment(reply)"
                      type="text"
                      size="small"
                      class="delete-btn"
                      @click="handleDeleteComment(reply)"
                    >
                      <el-icon><Delete /></el-icon>
                      删除
                    </el-button>
                  </div>
                </div>

                <div class="reply-content">{{ reply.content }}</div>
              </div>
            </div>
          </div>

          <el-pagination
            v-model:current-page="commentPage"
            :page-size="commentPageSize"
            :total="totalComments"
            layout="prev, pager, next"
            @current-change="fetchComments"
            class="comment-pagination"
          />
        </div>
      </el-card>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import dayjs from 'dayjs'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useUserStore } from '../stores/user'
import { postApi } from '../api/post'
import { commentApi, likeApi } from '../api/comment'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const loading = ref(true)
const post = ref({
  id: null,
  title: '',
  content: '',
  user_id: null,
  category_id: null,
  category: null,
  view_count: 0,
  like_count: 0,
  comment_count: 0,
  is_liked: false,
  is_top: false,
  author: null,
  created_at: null
})

const comments = ref([])
const commentsLoading = ref(false)
const commentPage = ref(1)
const commentPageSize = ref(10)
const totalComments = ref(0)

const newComment = ref('')
const submittingComment = ref(false)
const replyToComment = ref(null)
const replyContent = ref('')
const submittingReply = ref(false)

const renderedContent = computed(() => {
  if (!post.value.content) return ''
  const rawHtml = marked.parse(post.value.content)
  return DOMPurify.sanitize(rawHtml)
})

const canEdit = computed(() => {
  if (!userStore.isLoggedIn || !post.value.id) return false
  return post.value.user_id === userStore.userInfo?.id || userStore.isAdmin
})

function canDeleteComment(comment) {
  if (!userStore.isLoggedIn) return false
  if (comment.user_id === userStore.userInfo?.id) return true
  if (post.value.user_id === userStore.userInfo?.id) return true
  if (userStore.isAdmin) return true
  return false
}

async function fetchPost() {
  loading.value = true
  try {
    const postId = route.params.id
    const res = await postApi.getDetail(postId)
    post.value = res.data || {}
    totalComments.value = post.value.comment_count || 0
  } catch (error) {
    console.error('获取帖子详情失败:', error)
    ElMessage.error('获取帖子详情失败')
  } finally {
    loading.value = false
  }
}

async function fetchComments() {
  commentsLoading.value = true
  try {
    const postId = route.params.id
    const res = await commentApi.getList(postId, commentPage.value, commentPageSize.value)
    comments.value = res.data.comments || []
    totalComments.value = res.data.total || 0
  } catch (error) {
    console.error('获取评论列表失败:', error)
  } finally {
    commentsLoading.value = false
  }
}

async function handleLike() {
  if (!userStore.isLoggedIn) {
    ElMessage.warning('请先登录')
    return
  }

  try {
    const res = await likeApi.toggle({
      target_type: 'post',
      target_id: post.value.id
    })
    post.value.is_liked = res.data.is_liked
    post.value.like_count = res.data.like_count
  } catch (error) {
    console.error('点赞失败:', error)
  }
}

async function handleToggleTop() {
  try {
    await postApi.toggleTop({
      post_id: post.value.id,
      is_top: !post.value.is_top
    })
    post.value.is_top = !post.value.is_top
    ElMessage.success(post.value.is_top ? '置顶成功' : '取消置顶成功')
  } catch (error) {
    console.error('置顶操作失败:', error)
    ElMessage.error('操作失败')
  }
}

async function handleSubmitComment() {
  if (!newComment.value.trim()) {
    ElMessage.warning('请输入评论内容')
    return
  }

  submittingComment.value = true
  try {
    await commentApi.create({
      post_id: post.value.id,
      content: newComment.value.trim()
    })
    ElMessage.success('评论发表成功')
    newComment.value = ''
    commentPage.value = 1
    fetchComments()
    post.value.comment_count++
  } catch (error) {
    console.error('发表评论失败:', error)
  } finally {
    submittingComment.value = false
  }
}

function handleReply(comment) {
  replyToComment.value = comment
  replyContent.value = ''
}

function cancelReply() {
  replyToComment.value = null
  replyContent.value = ''
}

async function handleSubmitReply(comment) {
  if (!replyContent.value.trim()) {
    ElMessage.warning('请输入回复内容')
    return
  }

  submittingReply.value = true
  try {
    await commentApi.create({
      post_id: post.value.id,
      parent_id: comment.id,
      reply_to_user_id: comment.user_id,
      content: replyContent.value.trim()
    })
    ElMessage.success('回复发表成功')
    replyToComment.value = null
    replyContent.value = ''
    fetchComments()
    post.value.comment_count++
  } catch (error) {
    console.error('发表回复失败:', error)
  } finally {
    submittingReply.value = false
  }
}

function handleReplyToReply(reply, parentComment) {
  replyToComment.value = parentComment
  replyContent.value = `@${reply.author?.nickname || reply.author?.username} `
}

async function handleDeleteComment(comment) {
  try {
    await ElMessageBox.confirm('确定要删除这条评论吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await commentApi.delete(comment.id)
    ElMessage.success('删除成功')
    fetchComments()
    post.value.comment_count--
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除评论失败:', error)
    }
  }
}

async function handleCommentLike(comment) {
  if (!userStore.isLoggedIn) {
    ElMessage.warning('请先登录')
    return
  }

  try {
    const res = await likeApi.toggle({
      target_type: 'comment',
      target_id: comment.id
    })
    comment.is_liked = res.data.is_liked
    comment.like_count = res.data.like_count
  } catch (error) {
    console.error('点赞失败:', error)
  }
}

async function handleReplyLike(reply) {
  if (!userStore.isLoggedIn) {
    ElMessage.warning('请先登录')
    return
  }

  try {
    const res = await likeApi.toggle({
      target_type: 'comment',
      target_id: reply.id
    })
    reply.is_liked = res.data.is_liked
    reply.like_count = res.data.like_count
  } catch (error) {
    console.error('点赞失败:', error)
  }
}

async function handleDeletePost() {
  try {
    await ElMessageBox.confirm('确定要删除这篇帖子吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await postApi.delete(post.value.id)
    ElMessage.success('删除成功')
    router.push('/home')
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除帖子失败:', error)
    }
  }
}

function goToEditPost() {
  router.push(`/post/edit/${post.value.id}`)
}

function goToUserProfile(userId) {
  router.push(`/user/${userId}`)
}

function goToLogin() {
  router.push({
    path: '/login',
    query: { redirect: route.fullPath }
  })
}

function formatTime(time) {
  return dayjs(time).format('YYYY-MM-DD HH:mm')
}

watch(
  () => route.params.id,
  () => {
    fetchPost()
    commentPage.value = 1
    fetchComments()
  },
  { immediate: true }
)

onMounted(() => {
  fetchPost()
  fetchComments()
})
</script>

<style lang="scss" scoped>
.post-detail-container {
  max-width: 900px;
  margin: 0 auto;

  .loading-card {
    padding: 20px;
  }

  .post-card {
    margin-bottom: 20px;

    .post-header {
      .post-tags {
        margin-bottom: 12px;
        
        .el-tag {
          margin-right: 8px;
        }
      }

      .post-title {
        margin: 0 0 16px 0;
        font-size: 24px;
        color: #333;
        line-height: 1.4;
      }

      .post-meta {
        display: flex;
        justify-content: space-between;
        align-items: center;

        .author-info {
          display: flex;
          align-items: center;
          gap: 12px;
          cursor: pointer;

          .author-details {
            .author-name {
              font-size: 15px;
              font-weight: 500;
              color: #333;
            }

            .post-time {
              font-size: 13px;
              color: #909399;
              margin-top: 2px;
            }
          }
        }

        .post-actions {
          display: flex;
          gap: 8px;
        }
      }
    }

    .post-content {
      padding: 16px 0;
    }

    .post-footer {
      .post-stats {
        display: flex;
        gap: 24px;

        .stat-item {
          display: flex;
          align-items: center;
          gap: 6px;
          color: #909399;
          font-size: 14px;

          &.like-btn {
            cursor: pointer;
            transition: color 0.3s;

            &:hover {
              color: #409EFF;
            }

            &.liked {
              color: #f56c6c;
            }
          }
        }
      }
    }
  }

  .comments-card {
    .comments-header {
      h3 {
        margin: 0;
        font-size: 18px;
        color: #333;
      }
    }

    .comment-input-section {
      margin-bottom: 16px;

      .comment-actions {
        display: flex;
        justify-content: flex-end;
        margin-top: 12px;
      }
    }

    .login-prompt {
      margin-bottom: 16px;
    }

    .comments-list {
      .comment-item {
        padding: 16px 0;
        border-bottom: 1px solid #f0f0f0;

        &:last-child {
          border-bottom: none;
        }

        .comment-header {
          display: flex;
          align-items: flex-start;
          gap: 12px;

          .comment-info {
            flex: 1;

            .comment-author {
              display: flex;
              align-items: center;
              gap: 8px;

              .author-name {
                font-weight: 500;
                color: #333;
                font-size: 14px;
                cursor: pointer;

                &:hover {
                  color: #409EFF;
                }
              }

              .reply-to {
                font-size: 13px;
                color: #909399;

                .reply-name {
                  color: #606266;
                }
              }
            }

            .comment-time {
              font-size: 12px;
              color: #909399;
              margin-top: 2px;
            }
          }

          .comment-actions {
            display: flex;
            align-items: center;
            gap: 16px;

            .action-btn {
              display: flex;
              align-items: center;
              gap: 4px;
              color: #909399;
              font-size: 13px;
              cursor: pointer;
              transition: color 0.3s;

              &:hover {
                color: #409EFF;
              }

              &.like-btn {
                &.liked {
                  color: #f56c6c;
                }
              }
            }

            .delete-btn {
              color: #f56c6c;
            }
          }
        }

        .comment-content {
          margin-left: 48px;
          margin-top: 8px;
          color: #333;
          font-size: 14px;
          line-height: 1.6;
        }

        .reply-input-section {
          margin-left: 48px;
          margin-top: 12px;

          .reply-actions {
            display: flex;
            justify-content: flex-end;
            gap: 8px;
            margin-top: 8px;
          }
        }

        .replies-section {
          margin-left: 48px;
          margin-top: 12px;
          background-color: #f9f9f9;
          border-radius: 8px;
          padding: 12px;

          .reply-item {
            padding: 12px 0;
            border-bottom: 1px solid #e8e8e8;

            &:last-child {
              border-bottom: none;
            }

            .reply-header {
              display: flex;
              align-items: flex-start;
              gap: 10px;

              .reply-info {
                flex: 1;

                .reply-author {
                  display: flex;
                  align-items: center;
                  gap: 6px;

                  .author-name {
                    font-weight: 500;
                    color: #333;
                    font-size: 13px;
                    cursor: pointer;

                    &:hover {
                      color: #409EFF;
                    }
                  }

                  .reply-to {
                    font-size: 12px;
                    color: #909399;

                    .reply-name {
                      color: #606266;
                    }
                  }
                }

                .reply-time {
                  font-size: 12px;
                  color: #909399;
                  margin-top: 2px;
                }
              }

              .reply-actions {
                display: flex;
                align-items: center;
                gap: 12px;

                .action-btn {
                  display: flex;
                  align-items: center;
                  gap: 4px;
                  color: #909399;
                  font-size: 12px;
                  cursor: pointer;
                  transition: color 0.3s;

                  &:hover {
                    color: #409EFF;
                  }

                  &.like-btn {
                    &.liked {
                      color: #f56c6c;
                    }
                  }
                }

                .delete-btn {
                  color: #f56c6c;
                }
              }
            }

            .reply-content {
              margin-left: 38px;
              margin-top: 6px;
              color: #333;
              font-size: 13px;
              line-height: 1.5;
            }
          }
        }
      }
    }

    .comment-pagination {
      margin-top: 20px;
      display: flex;
      justify-content: center;
    }
  }
}
</style>
