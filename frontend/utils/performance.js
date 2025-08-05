/**
 * 性能优化工具函数
 */

// 防抖函数
export function debounce(func, wait, immediate = false) {
  let timeout;
  return function executedFunction(...args) {
    const later = () => {
      timeout = null;
      if (!immediate) func(...args);
    };
    const callNow = immediate && !timeout;
    clearTimeout(timeout);
    timeout = setTimeout(later, wait);
    if (callNow) func(...args);
  };
}

// 节流函数
export function throttle(func, limit) {
  let inThrottle;
  return function() {
    const args = arguments;
    const context = this;
    if (!inThrottle) {
      func.apply(context, args);
      inThrottle = true;
      setTimeout(() => inThrottle = false, limit);
    }
  };
}

// 批量更新数据，减少setData调用次数
export function batchSetData(page, updates, delay = 16) {
  if (!page._batchTimer) {
    page._batchTimer = setTimeout(() => {
      page.setData(updates);
      page._batchTimer = null;
    }, delay);
  } else {
    // 如果已经有定时器，合并更新
    clearTimeout(page._batchTimer);
    page._batchTimer = setTimeout(() => {
      page.setData(updates);
      page._batchTimer = null;
    }, delay);
  }
}

// 清理页面定时器
export function clearPageTimers(page) {
  if (page._batchTimer) {
    clearTimeout(page._batchTimer);
    page._batchTimer = null;
  }
  
  // 清理所有以Timer结尾的属性
  Object.keys(page).forEach(key => {
    if (key.endsWith('Timer') && page[key]) {
      if (typeof page[key] === 'number') {
        clearTimeout(page[key]);
        clearInterval(page[key]);
      }
      page[key] = null;
    }
  });
}

// 优化滚动事件
export function optimizeScroll(callback, delay = 16) {
  let ticking = false;
  return function() {
    if (!ticking) {
      requestAnimationFrame(() => {
        callback.apply(this, arguments);
        ticking = false;
      });
      ticking = true;
    }
  };
}

// 图片懒加载
export function lazyLoadImage(selector, callback) {
  const observer = new IntersectionObserver((entries) => {
    entries.forEach(entry => {
      if (entry.isIntersecting) {
        callback(entry.target);
        observer.unobserve(entry.target);
      }
    });
  });
  
  const elements = document.querySelectorAll(selector);
  elements.forEach(el => observer.observe(el));
  
  return observer;
} 