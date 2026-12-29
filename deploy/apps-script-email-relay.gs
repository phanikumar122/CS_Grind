/**
 * CS Grind Year — Google Apps Script HTTPS Email Relay
 *
 * Free email relay running on Google's servers over HTTPS (port 443),
 * bypassing blocked outbound SMTP ports on cloud sandboxes like InstaBox.
 *
 * Setup:
 * 1. Open https://script.google.com and click "New project".
 * 2. Paste this entire file into Code.gs (replace the default code).
 * 3. Go to Project Settings (gear icon) -> Script properties -> Add script property:
 *      Property: RELAY_SECRET
 *      Value:    <long random hex string, e.g. from `openssl rand -hex 32`>
 * 4. Click Deploy -> New deployment -> Select type: Web app
 *      Description:    CS Grind Email Relay
 *      Execute as:     Me
 *      Who has access: Anyone
 * 5. Click Deploy, authorize MailApp permission (Advanced -> Go to project -> Allow),
 *    and copy the Web app URL (ends in /exec).
 * 6. On InstaBox, put these in .env (using the same RELAY_SECRET):
 *      EMAIL_PROVIDER=apps_script
 *      GAS_WEBHOOK_URL=https://script.google.com/macros/s/.../exec
 *      GAS_WEBHOOK_SECRET=<same random hex string>
 *      GAS_FROM_EMAIL=CS Grind Year <your-gmail@gmail.com>
 */

function doPost(e) {
  try {
    if (!e || !e.postData || !e.postData.contents) {
      return jsonResponse({ ok: false, error: "empty request body", retryable: false });
    }

    var expected = PropertiesService.getScriptProperties().getProperty("RELAY_SECRET");
    if (!expected) {
      return jsonResponse({ ok: false, error: "RELAY_SECRET is not configured", retryable: false });
    }

    var payload;
    try {
      payload = JSON.parse(e.postData.contents);
    } catch (_) {
      return jsonResponse({ ok: false, error: "invalid JSON body", retryable: false });
    }

    if (typeof payload.secret !== "string" || !timingSafeEqual(payload.secret, expected)) {
      return jsonResponse({ ok: false, error: "unauthorized", retryable: false });
    }

    var to = typeof payload.to === "string" ? payload.to.trim() : "";
    var subject = typeof payload.subject === "string" ? payload.subject.trim() : "";
    var text = typeof payload.text === "string" ? payload.text : "";
    var html = typeof payload.html === "string" ? payload.html : "";
    var name = typeof payload.name === "string" && payload.name.trim() ? payload.name.trim() : "CS Grind Year";

    if (!to || to.indexOf("\r") !== -1 || to.indexOf("\n") !== -1 || to.indexOf("@") === -1) {
      return jsonResponse({ ok: false, error: "invalid recipient", retryable: false });
    }
    if (!subject || subject.indexOf("\r") !== -1 || subject.indexOf("\n") !== -1) {
      return jsonResponse({ ok: false, error: "invalid subject", retryable: false });
    }
    if (!text && !html) {
      return jsonResponse({ ok: false, error: "message body is empty", retryable: false });
    }

    var options = {
      to: to,
      subject: subject,
      body: text || subject,
      name: name,
    };
    if (html) {
      options.htmlBody = html;
    }

    MailApp.sendEmail(options);

    var id =
      typeof payload.idempotency_key === "string" && payload.idempotency_key.trim()
        ? payload.idempotency_key.trim()
        : Utilities.getUuid();

    return jsonResponse({ ok: true, id: id });
  } catch (err) {
    var msg = err && err.message ? String(err.message) : "send failed";
    var quotaExceeded = msg.toLowerCase().indexOf("too many") !== -1 || msg.toLowerCase().indexOf("limit") !== -1;
    return jsonResponse({ ok: false, error: msg.slice(0, 300), retryable: !quotaExceeded });
  }
}

function timingSafeEqual(a, b) {
  if (a.length !== b.length) {
    return false;
  }
  var diff = 0;
  for (var i = 0; i < a.length; i++) {
    diff |= a.charCodeAt(i) ^ b.charCodeAt(i);
  }
  return diff === 0;
}

function jsonResponse(obj) {
  return ContentService.createTextOutput(JSON.stringify(obj)).setMimeType(ContentService.MimeType.JSON);
}
