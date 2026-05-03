import request from '../utils/request'

export const uploadApi = {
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
  }
}
