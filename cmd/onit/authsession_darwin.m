#import <AppKit/AppKit.h>
#import <AuthenticationServices/AuthenticationServices.h>

// Microsoft sign-in inside an ASWebAuthenticationSession instead of the
// default browser. On a managed Mac the Microsoft Enterprise SSO plug-in
// (Company Portal / Platform SSO) intercepts login.microsoftonline.com loads
// made through this session, so a sign-in frequency policy is satisfied by
// the device's own credential: prompt=none completes without a click. The
// session shares Safari's cookies, so a manual sign-in here also sticks.
//
// The redirect is onIT's http://localhost listener, which ASWebAuthentication
// Session cannot match as a callback, so the sheet never completes by itself:
// the listener receives the code, Go calls onitCloseAuthSession. If the user
// closes the sheet first, onitAuthSessionCancelled tells Go.

extern void onitAuthSessionCancelled(void);

@interface OnitAuthAnchor : NSObject <ASWebAuthenticationPresentationContextProviding>
@end

@implementation OnitAuthAnchor
- (ASPresentationAnchor)presentationAnchorForWebAuthenticationSession:
    (ASWebAuthenticationSession *)session {
	(void)session;
	NSWindow *w = [NSApp keyWindow] ?: [NSApp mainWindow];
	if (w == nil) {
		for (NSWindow *c in [NSApp windows]) {
			if ([c isVisible]) { w = c; break; }
		}
	}
	return w ?: [NSApp windows].firstObject;
}
@end

static ASWebAuthenticationSession *current;
static OnitAuthAnchor *anchor;

int onitOpenInSSOBrowser(const char *raw);

// onitOpenAuthSession starts the session on the main thread; returns 0 if the
// URL is unusable. If the sheet cannot be shown (no window to attach to — a
// menu-bar-only moment), the URL goes to the SSO browser instead, so the
// sign-in still happens. Only the user closing the sheet reports a cancel.
int onitOpenAuthSession(const char *raw) {
	NSString *str = [NSString stringWithUTF8String:raw];
	NSURL *u = [NSURL URLWithString:str];
	if (u == nil) return 0;
	dispatch_async(dispatch_get_main_queue(), ^{
		[current cancel];
		current = nil;
		if (anchor == nil) anchor = [OnitAuthAnchor new];
		ASWebAuthenticationSession *s;
		__block __weak ASWebAuthenticationSession *ws = nil;
		s = [[ASWebAuthenticationSession alloc]
		          initWithURL:u
		    callbackURLScheme:nil
		    completionHandler:^(NSURL *cb, NSError *err) {
			    (void)cb;
			    // Go closing the sheet clears `current` first, so a session
			    // that is no longer current ended on purpose
			    if (err == nil || ws == nil || current != ws) return;
			    current = nil;
			    if (err.code == ASWebAuthenticationSessionErrorCodeCanceledLogin) {
				    onitAuthSessionCancelled();
			    } else {
				    NSLog(@"onIT sign-in sheet failed (%@); using the browser", err);
				    onitOpenInSSOBrowser(str.UTF8String);
			    }
		    }];
		ws = s;
		s.presentationContextProvider = anchor;
		s.prefersEphemeralWebBrowserSession = NO; // keep the SSO cookies
		current = s;
		if (![s start]) {
			current = nil;
			onitOpenInSSOBrowser(str.UTF8String);
		}
	});
	return 1;
}

void onitCloseAuthSession(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		ASWebAuthenticationSession *s = current;
		current = nil;
		[s cancel];
	});
}

// onitOpenInSSOBrowser is the fallback: Edge (Enterprise SSO built in) when
// installed, else Safari (also handled by the SSO plug-in) — never the
// default browser, which is often Chrome without the Microsoft extension.
int onitOpenInSSOBrowser(const char *raw) {
	@autoreleasepool {
		NSURL *u = [NSURL URLWithString:[NSString stringWithUTF8String:raw]];
		if (u == nil) return 0;
		NSWorkspace *ws = [NSWorkspace sharedWorkspace];
		NSURL *app = [ws URLForApplicationWithBundleIdentifier:@"com.microsoft.edgemac"]
		    ?: [ws URLForApplicationWithBundleIdentifier:@"com.apple.Safari"];
		if (app == nil) return 0;
		[ws openURLs:@[ u ]
		    withApplicationAtURL:app
		           configuration:[NSWorkspaceOpenConfiguration configuration]
		       completionHandler:nil];
		return 1;
	}
}
