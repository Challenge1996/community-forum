<template>
  <el-footer class="app-footer">
    <div class="footer-container">
      <div class="footer-content">
        <div class="footer-section">
          <div class="footer-logo">
            <el-icon :size="24" color="#409EFF">
              <ChatDotRound />
            </el-icon>
            <span class="logo-text">社区论坛</span>
          </div>
          <p class="footer-desc">一个友好的社区交流平台</p>
        </div>
        
        <div class="footer-section">
          <h4>快速链接</h4>
          <ul>
            <li><router-link to="/home">首页</router-link></li>
            <li><router-link to="/post/create">发布帖子</router-link></li>
            <li><router-link to="/my/posts">我的帖子</router-link></li>
          </ul>
        </div>
        
        <div class="footer-section">
          <h4>关于我们</h4>
          <ul>
            <li><a href="#">关于平台</a></li>
            <li><a href="#">使用条款</a></li>
            <li><a href="#">隐私政策</a></li>
            <li><a href="#">联系我们</a></li>
          </ul>
        </div>
      </div>
      
      <div class="footer-bottom">
        <p>&copy; 2024 社区论坛. All rights reserved.</p>
      </div>
    </div>
  </el-footer>
</template>

<script setup>
</script>

<style lang="scss" scoped>
.app-footer {
  background-color: #fff;
  border-top: 1px solid #e4e7ed;
  padding: 0;
  
  .footer-container {
    max-width: 1200px;
    margin: 0 auto;
    padding: 0 20px;
  }
  
  .footer-content {
    display: flex;
    justify-content: space-between;
    padding: 30px 0;
    flex-wrap: wrap;
    gap: 30px;
  }
  
  .footer-section {
    flex: 1;
    min-width: 200px;
    
    .footer-logo {
      display: flex;
      align-items: center;
      gap: 8px;
      margin-bottom: 12px;
      
      .logo-text {
        font-size: 18px;
        font-weight: 600;
        color: #333;
      }
    }
    
    .footer-desc {
      color: #909399;
      font-size: 14px;
      line-height: 1.6;
    }
    
    h4 {
      font-size: 16px;
      color: #333;
      margin-bottom: 16px;
    }
    
    ul {
      list-style: none;
      padding: 0;
      margin: 0;
      
      li {
        margin-bottom: 10px;
        
        a, :deep(.router-link-active) {
          color: #606266;
          text-decoration: none;
          font-size: 14px;
          
          &:hover {
            color: #409EFF;
          }
        }
      }
    }
  }
  
  .footer-bottom {
    border-top: 1px solid #e4e7ed;
    padding: 20px 0;
    text-align: center;
    
    p {
      color: #909399;
      font-size: 14px;
      margin: 0;
    }
  }
}
</style>
