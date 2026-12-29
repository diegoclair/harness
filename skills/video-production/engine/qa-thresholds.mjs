// The one place a QA limit is set: a check that disagrees with a film changes here, never inside the check.
export const THRESHOLDS = {
  durationToleranceSec: 0.15,
  // Only a film that declares a target is held to one: an approved script sets its own length.
  targetToleranceSec: 3,
  loudnessLufs: -14,
  loudnessToleranceLu: 0.5,
  truePeakDbtp: -1,
  firstSpeechSec: 0.5,
  hookEndSec: 3,
  transcriptMaxMismatch: 0.1,
  lineMinCoverage: 0.5,
  // A caption follows speech, so its floor is what a phone reader catches, not the reading rule of static text.
  captionMinSec: 0.45,
  captionMaxWps: 6,
  stillMaxSec: 2.5,
  // Mean absolute luma difference, 0 to 255, on the small grey frames QA samples.
  stillDiff: 1.2,
  stillSampleFps: 10,
  frame0MinStd: 8,
  readingWps: 3,
  readingExtraSec: 1,
  // A film's text is met while a voice says it, so it needs less than an end card does. Three words were
  // read in 0.8 s, four were refused at 0.7 s, and a single chip at 0.3 s.
  glanceMinSec: 0.8,
  glanceWps: 3.75,
  // Points on a phone held in the hand, the film as wide as the screen. Texts of 7 and 8 were refused as too small, 14 was read at ease.
  phoneTextMinPt: 9,
};
