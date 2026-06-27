// frontend/src/utils/leaflet-setup.js
/**
 * Leaflet 图标配置 — tar1090 风格按数据源/状态着色
 */
import * as L from 'leaflet'
import iconRetinaUrl from 'leaflet/dist/images/marker-icon-2x.png'
import iconUrl from 'leaflet/dist/images/marker-icon.png'
import shadowUrl from 'leaflet/dist/images/marker-shadow.png'

import 'leaflet/dist/leaflet.css'

// 设置默认图标
export function setupLeafletIcons() {
  // 如果你有默认图标，可以设置
  // 这里不设置默认，直接返回自定义图标
}

let _initialized = false

export const oldsetupLeafletIcons = () => {
  if (_initialized) return
  delete L.Icon.Default.prototype._getIconUrl
  L.Icon.Default.mergeOptions({ iconRetinaUrl, iconUrl, shadowUrl })
  _initialized = true
}

/**
 * 创建无人机标记图标 — tar1090 按数据源着色风格
 * 绿色 = 合规/确认
 * 蓝色 = ASTM 标准
 * 红色 = 不合规/警告
 * 黄色 = 未知/待确认
 */
export const oldcreateDroneIcon = (color = 'green', size = 12) => {
  const palette = {
    green: { bg: '#19d27a', border: '#0f9d58' },
    blue: { bg: '#56a8ff', border: '#3182ce' },
    red: { bg: '#ff4d6d', border: '#cc0000' },
    yellow: { bg: '#fbcc4a', border: '#d4a017' },
    orange: { bg: '#ff9633', border: '#cc6600' },
    gray: { bg: '#999', border: '#666' },
  }
  const c = palette[color] || palette.green

  return L.divIcon({
    html: `<div style="
      width: ${size}px; height: ${size}px;
      background: ${c.bg};
      border: 2px solid ${c.border};
      border-radius: 50%;
      box-shadow: 0 0 4px rgba(0,0,0,.3);
    "></div>`,
    className: '',
    iconSize: [size, size],
    iconAnchor: [size / 2, size / 2],
  })
}

/**
 * 创建飞机方向标记（三角形，带方向指示）
 */
export const createDirectionIcon = (heading = 0, color = 'blue', size = 14) => {
  const palette = {
    green: '#19d27a',
    blue: '#56a8ff',
    red: '#ff4d6d',
    yellow: '#fbcc4a',
  }
  const fill = palette[color] || palette.blue

  return L.divIcon({
    html: `<div style="
      width: 0; height: 0;
      border-left: ${size / 2}px solid transparent;
      border-right: ${size / 2}px solid transparent;
      border-bottom: ${size}px solid ${fill};
      transform: rotate(${heading}deg);
      filter: drop-shadow(0 1px 2px rgba(0,0,0,.3));
    "></div>`,
    className: '',
    iconSize: [size, size],
    iconAnchor: [size / 2, size / 2],
  })
}


/**
 * 创建一个无人机样式的 DivIcon
 * @param {string} color 图标颜色 (如 '#3182ce' 或 'blue')
 * @param {number} size 图标大小 (像素)
 * @returns {L.DivIcon}
 */
export function createDroneIcon(color = '#3182ce', size = 16) {
  // 颜色映射（如果传入简写）
  const colorMap = {
    blue: '#3182ce',
    green: '#38a169',
    red: '#e53e3e',
    orange: '#dd6b20',
  }
  const fillColor = colorMap[color] || color || '#3182ce'

  // 无人机 SVG (四轴飞行器，俯视图)
  const svg = `
    <svg viewBox="0 0 24 24" fill="none" stroke="${fillColor}" stroke-width="2">
  <circle cx="12" cy="12" r="4" fill="${fillColor}" stroke="white" stroke-width="1"/>
  <line x1="12" y1="4" x2="12" y2="2" stroke="${fillColor}" stroke-width="2" stroke-linecap="round"/>
  <line x1="12" y1="20" x2="12" y2="22" stroke="${fillColor}" stroke-width="2" stroke-linecap="round"/>
  <line x1="4" y1="12" x2="2" y2="12" stroke="${fillColor}" stroke-width="2" stroke-linecap="round"/>
  <line x1="20" y1="12" x2="22" y2="12" stroke="${fillColor}" stroke-width="2" stroke-linecap="round"/>
  <circle cx="12" cy="3" r="1.5" fill="${fillColor}" opacity="0.6"/>
  <circle cx="12" cy="21" r="1.5" fill="${fillColor}" opacity="0.6"/>
  <circle cx="3" cy="12" r="1.5" fill="${fillColor}" opacity="0.6"/>
  <circle cx="21" cy="12" r="1.5" fill="${fillColor}" opacity="0.6"/>
</svg>
  `

  return L.divIcon({
    html: svg,
    className: 'drone-icon',
    iconSize: [size, size],
    iconAnchor: [size/2, size/2], // 中心定位
    popupAnchor: [0, -size/2],
  })
}