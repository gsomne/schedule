// Иконки Material Symbols (outlined). Подключаем по одной, чтобы в сборку
// попали только нужные, а не весь набор из тысяч файлов.
import menu from '@material-symbols/svg-400/outlined/menu.svg?raw'
import chevronLeft from '@material-symbols/svg-400/outlined/chevron_left.svg?raw'
import chevronRight from '@material-symbols/svg-400/outlined/chevron_right.svg?raw'
import calendarMonth from '@material-symbols/svg-400/outlined/calendar_month.svg?raw'
import campaign from '@material-symbols/svg-400/outlined/campaign.svg?raw'
import assignment from '@material-symbols/svg-400/outlined/assignment.svg?raw'
import group from '@material-symbols/svg-400/outlined/group.svg?raw'
import add from '@material-symbols/svg-400/outlined/add.svg?raw'
import edit from '@material-symbols/svg-400/outlined/edit.svg?raw'
import deleteIcon from '@material-symbols/svg-400/outlined/delete.svg?raw'
import close from '@material-symbols/svg-400/outlined/close.svg?raw'
import pushPin from '@material-symbols/svg-400/outlined/keep.svg?raw'
import priorityHigh from '@material-symbols/svg-400/outlined/priority_high.svg?raw'
import cloudDone from '@material-symbols/svg-400/outlined/cloud_done.svg?raw'
import cloudOff from '@material-symbols/svg-400/outlined/cloud_off.svg?raw'
import sync from '@material-symbols/svg-400/outlined/sync.svg?raw'
import check from '@material-symbols/svg-400/outlined/check.svg?raw'
import contentCopy from '@material-symbols/svg-400/outlined/content_copy.svg?raw'
import refresh from '@material-symbols/svg-400/outlined/refresh.svg?raw'
import logout from '@material-symbols/svg-400/outlined/logout.svg?raw'
import locationOn from '@material-symbols/svg-400/outlined/location_on.svg?raw'
import person from '@material-symbols/svg-400/outlined/person.svg?raw'
import schedule from '@material-symbols/svg-400/outlined/schedule.svg?raw'
import eventBusy from '@material-symbols/svg-400/outlined/event_busy.svg?raw'
import swapHoriz from '@material-symbols/svg-400/outlined/swap_horiz.svg?raw'
import installDesktop from '@material-symbols/svg-400/outlined/install_desktop.svg?raw'
import arrowBack from '@material-symbols/svg-400/outlined/arrow_back.svg?raw'
import error from '@material-symbols/svg-400/outlined/error.svg?raw'
import moreVert from '@material-symbols/svg-400/outlined/more_vert.svg?raw'
import visibility from '@material-symbols/svg-400/outlined/visibility.svg?raw'
import today from '@material-symbols/svg-400/outlined/today.svg?raw'
import taskAlt from '@material-symbols/svg-400/outlined/task_alt.svg?raw'
import login from '@material-symbols/svg-400/outlined/login.svg?raw'
import keyboardArrowDown from '@material-symbols/svg-400/outlined/keyboard_arrow_down.svg?raw'
import meetingRoom from '@material-symbols/svg-400/outlined/meeting_room.svg?raw'

export const ICONS = {
  menu: menu,
  chevron_left: chevronLeft,
  chevron_right: chevronRight,
  calendar_month: calendarMonth,
  campaign: campaign,
  assignment: assignment,
  group: group,
  add: add,
  edit: edit,
  delete: deleteIcon,
  close: close,
  push_pin: pushPin,
  priority_high: priorityHigh,
  cloud_done: cloudDone,
  cloud_off: cloudOff,
  sync: sync,
  check: check,
  content_copy: contentCopy,
  refresh: refresh,
  logout: logout,
  location_on: locationOn,
  person: person,
  schedule: schedule,
  event_busy: eventBusy,
  swap_horiz: swapHoriz,
  install_desktop: installDesktop,
  arrow_back: arrowBack,
  error: error,
  more_vert: moreVert,
  visibility: visibility,
  today: today,
  task_alt: taskAlt,
  login: login,
  keyboard_arrow_down: keyboardArrowDown,
  meeting_room: meetingRoom,
} as const

export type IconName = keyof typeof ICONS
