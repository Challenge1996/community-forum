import request from '../utils/request'

export const uploadApi = {
  async getUploadConfig() {
    const response = await request.get('/upload/config')
    if (response.code === 200) {
      return response.data
    }
    throw new Error(response.message || '获取上传配置失败')
  },

  uploadImage(file, onProgress) {
    const formData = new FormData()
    formData.append('image', file)

    return request.post('/upload/image', formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      },
      onUploadProgress: (progressEvent) => {
        if (onProgress && progressEvent.total > 0) {
          const percent = Math.round((progressEvent.loaded * 100) / progressEvent.total)
          onProgress(percent)
        }
      }
    })
  },

  uploadImages(files, onProgress) {
    const formData = new FormData()
    files.forEach(file => {
      formData.append('images', file)
    })

    return request.post('/upload/images', formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      },
      onUploadProgress: (progressEvent) => {
        if (onProgress && progressEvent.total > 0) {
          const percent = Math.round((progressEvent.loaded * 100) / progressEvent.total)
          onProgress(percent)
        }
      }
    })
  },

  async uploadToQiniu(file, upToken, domain, onProgress) {
    const formData = new FormData()
    formData.append('token', upToken)
    formData.append('file', file)

    const response = await fetch('https://upload.qiniup.com', {
      method: 'POST',
      body: formData
    })

    if (!response.ok) {
      throw new Error(`上传失败: ${response.status}`)
    }

    const result = await response.json()
    
    if (result.error) {
      throw new Error(result.error)
    }

    return {
      url: `${domain}/${result.key}`,
      filename: result.key,
      hash: result.hash,
      fsize: result.fsize,
      bucket: result.bucket
    }
  },

  buildQiniuUrl(domain, key) {
    if (!domain || !key) {
      return ''
    }
    const normalizedDomain = domain.endsWith('/') ? domain : domain + '/'
    return normalizedDomain + key
  }
}
