const feedback = window.Telegram?.WebApp?.HapticFeedback

export const haptics = {
  tap: () => feedback?.impactOccurred('light'),
  success: () => feedback?.notificationOccurred('success'),
  warning: () => feedback?.notificationOccurred('warning'),
}
