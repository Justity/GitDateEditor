'use strict';

export function parseOffset(iso) {
  const m = iso.match(/([+-]\d{2}:\d{2})$/);
  return m ? m[1] : '+00:00';
}

export function offsetToMinutes(offset) {
  const sign = offset[0] === '-' ? -1 : 1;
  const [oh, om] = offset.slice(1).split(':').map(Number);
  return sign * (oh * 60 + om);
}

// Format an ISO string for compact table display: "YYYY-MM-DD HH:mm:ss ±HH:MM"
export function formatDisplay(iso) {
  if (!iso) return '';
  const datePart = iso.slice(0, 19).replace('T', ' ');
  return datePart + ' ' + parseOffset(iso);
}

// Convert an RFC3339 string into the value expected by <input type="datetime-local">
export function isoToLocalInputValue(iso) {
  return iso.slice(0, 19);
}

// Combine a datetime-local value ("YYYY-MM-DDTHH:mm[:ss]") with an explicit
// UTC offset ("+02:00") into a full RFC3339 string.
export function combineLocalValueAndOffset(localValue, offset) {
  let v = localValue;
  if (v.length === 16) v += ':00'; // no seconds picked
  return v + offset;
}

// Shift an RFC3339 timestamp by deltaMs while preserving its original offset label.
export function shiftIso(iso, deltaMs) {
  const offset = parseOffset(iso);
  const offsetMinutes = offsetToMinutes(offset);
  const instant = new Date(iso).getTime() + deltaMs;
  const shifted = new Date(instant + offsetMinutes * 60000);
  const pad = (n) => String(n).padStart(2, '0');
  const y = shifted.getUTCFullYear();
  const mo = pad(shifted.getUTCMonth() + 1);
  const da = pad(shifted.getUTCDate());
  const h = pad(shifted.getUTCHours());
  const mi = pad(shifted.getUTCMinutes());
  const se = pad(shifted.getUTCSeconds());
  return `${y}-${mo}-${da}T${h}:${mi}:${se}${offset}`;
}

// Returns this machine's current UTC offset as "+02:00" / "-05:00", used to
// tag freshly-generated dates (the distribute period is entered in the
// user's local wall-clock time).
export function localOffsetString() {
  const totalMin = -new Date().getTimezoneOffset();
  const sign = totalMin >= 0 ? '+' : '-';
  const abs = Math.abs(totalMin);
  const hh = String(Math.floor(abs / 60)).padStart(2, '0');
  const mm = String(abs % 60).padStart(2, '0');
  return `${sign}${hh}:${mm}`;
}

export function dateToIsoWithOffset(date, offset) {
  const pad = (n) => String(n).padStart(2, '0');
  const y = date.getFullYear();
  const mo = pad(date.getMonth() + 1);
  const da = pad(date.getDate());
  const h = pad(date.getHours());
  const mi = pad(date.getMinutes());
  const se = pad(date.getSeconds());
  return `${y}-${mo}-${da}T${h}:${mi}:${se}${offset}`;
}

export function timeStringToMinutes(hhmm) {
  if (!hhmm) return null;
  const parts = hhmm.split(':').map(Number);
  if (parts.length < 2 || parts.some(Number.isNaN)) return null;
  return parts[0] * 60 + parts[1];
}

// Splits [start, end) into a list of {start,end} millisecond intervals, one
// per day, with the given lunch break (minutes since local midnight) cut out
// of each day if provided.
export function buildAvailableIntervals(start, end, lunchStartMin, lunchEndMin) {
  const intervals = [];
  let dayStart = new Date(start.getFullYear(), start.getMonth(), start.getDate(), 0, 0, 0, 0);
  const hasLunch = lunchStartMin != null && lunchEndMin != null;

  while (dayStart.getTime() < end.getTime()) {
    const dayEnd = new Date(dayStart.getTime() + 24 * 3600000);
    const rangeStart = new Date(Math.max(dayStart.getTime(), start.getTime()));
    const rangeEnd = new Date(Math.min(dayEnd.getTime(), end.getTime()));

    if (rangeEnd.getTime() > rangeStart.getTime()) {
      if (hasLunch) {
        const lunchStart = new Date(dayStart.getTime() + lunchStartMin * 60000);
        const lunchEnd = new Date(dayStart.getTime() + lunchEndMin * 60000);

        const beforeEnd = new Date(Math.min(rangeEnd.getTime(), lunchStart.getTime()));
        if (beforeEnd.getTime() > rangeStart.getTime()) {
          intervals.push({ start: rangeStart.getTime(), end: beforeEnd.getTime() });
        }
        const afterStart = new Date(Math.max(rangeStart.getTime(), lunchEnd.getTime()));
        if (rangeEnd.getTime() > afterStart.getTime()) {
          intervals.push({ start: afterStart.getTime(), end: rangeEnd.getTime() });
        }
      } else {
        intervals.push({ start: rangeStart.getTime(), end: rangeEnd.getTime() });
      }
    }
    dayStart = dayEnd;
  }
  return intervals;
}

// Maps a virtual "available time elapsed" offset (which skips lunch breaks)
// back onto a real wall-clock Date, by walking through the available intervals.
export function mapOffsetToDate(offsetMs, intervals) {
  let remaining = offsetMs;
  for (const iv of intervals) {
    const dur = iv.end - iv.start;
    if (remaining <= dur) return new Date(iv.start + remaining);
    remaining -= dur;
  }
  const last = intervals[intervals.length - 1];
  return new Date(last.end);
}
