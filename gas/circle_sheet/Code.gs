/**
 * Circle Sheet 書き込み用 GAS Web アプリ（仕様: document/gas/circle_sheet.md）
 *
 * デプロイ: 「自分として実行」「全員がアクセス可能」（専用の Google アカウントで）
 * スクリプトプロパティ:
 *   LINE_CHANNEL_ID  LINE Login チャネルの Channel ID
 *   CIRCLE_SHEETS    {"<circle_key>":{"id":"<spreadsheetId>","sheet":"<タブ名>"}, ...}（circle_key = アプリのサークル ID。sheet 省略時は先頭のタブ）
 *
 * 書き込み専用: 読み出し用のエンドポイント（doGet）は作らない。レスポンスにシートの内容を含めない。
 * 本名・学籍番号はログ・エラーメッセージに出さない。
 */
var VERIFY_URL = 'https://api.line.me/oauth2/v2.1/verify';

function doPost(e) {
  var lock = LockService.getScriptLock();
  try {
    lock.waitLock(10000);
    var body = JSON.parse(e.postData.contents);
    var lineUserId = verifyIdToken_(body.id_token);
    var target = lookupTarget_(body.circle_key);
    var realName = requireText_(body.real_name);
    var studentId = requireText_(body.student_id);
    upsert_(target, lineUserId, realName, studentId);
    return json_({ status: 'ok' });
  } catch (err) {
    return json_({ status: 'error', message: String(err.message || err) });
  } finally {
    lock.releaseLock();
  }
}

// GAS 自身が LINE に問い合わせて確認する（アプリの検証結果は信用しない）
function verifyIdToken_(idToken) {
  if (!idToken) throw new Error('id_token is required');
  var res = UrlFetchApp.fetch(VERIFY_URL, {
    method: 'post',
    payload: {
      id_token: idToken,
      client_id: PropertiesService.getScriptProperties().getProperty('LINE_CHANNEL_ID'),
    },
    muteHttpExceptions: true,
  });
  if (res.getResponseCode() !== 200) throw new Error('invalid id_token');
  var sub = JSON.parse(res.getContentText()).sub;
  if (!sub) throw new Error('invalid id_token');
  return sub;
}

// 書き込み先はフロントに決めさせない。対応表から引く
function lookupTarget_(circleKey) {
  var map = JSON.parse(PropertiesService.getScriptProperties().getProperty('CIRCLE_SHEETS') || '{}');
  var t = typeof circleKey === 'string' && Object.prototype.hasOwnProperty.call(map, circleKey) ? map[circleKey] : null;
  if (!t || !t.id) throw new Error('unknown circle');
  return t;
}

function requireText_(v) {
  var s = typeof v === 'string' ? v.trim() : '';
  if (!s || s.length > 100) throw new Error('invalid input');
  return s;
}

// line_user_id をキーに upsert。A: line_user_id, B: real_name, C: student_id, D: created_at, E: updated_at
function upsert_(target, lineUserId, realName, studentId) {
  var ss = SpreadsheetApp.openById(target.id);
  var sheet = target.sheet ? ss.getSheetByName(target.sheet) : ss.getSheets()[0];
  if (!sheet) throw new Error('sheet not found');
  var now = new Date();
  var last = sheet.getLastRow();
  var ids = last > 0 ? sheet.getRange(1, 1, last, 1).getValues() : [];
  for (var i = 0; i < ids.length; i++) {
    if (ids[i][0] === lineUserId) {
      sheet.getRange(i + 1, 2, 1, 2).setValues([[realName, studentId]]);
      sheet.getRange(i + 1, 5).setValue(now);
      return;
    }
  }
  sheet.appendRow([lineUserId, realName, studentId, now, now]);
}

function json_(obj) {
  return ContentService.createTextOutput(JSON.stringify(obj)).setMimeType(ContentService.MimeType.JSON);
}
