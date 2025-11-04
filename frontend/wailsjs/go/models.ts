export namespace models {
	
	export class AdminResetPasswordRequest {
	    request_id: number;
	    approve: boolean;
	    admin_msg: string;
	
	    static createFrom(source: any = {}) {
	        return new AdminResetPasswordRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.request_id = source["request_id"];
	        this.approve = source["approve"];
	        this.admin_msg = source["admin_msg"];
	    }
	}
	export class CheckResetRequestStatusRequest {
	    account: string;
	    captcha: string;
	    captcha_id: string;
	
	    static createFrom(source: any = {}) {
	        return new CheckResetRequestStatusRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.account = source["account"];
	        this.captcha = source["captcha"];
	        this.captcha_id = source["captcha_id"];
	    }
	}
	export class ForgotPasswordRequest {
	    account: string;
	    reason: string;
	    captcha: string;
	    captcha_id: string;
	
	    static createFrom(source: any = {}) {
	        return new ForgotPasswordRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.account = source["account"];
	        this.reason = source["reason"];
	        this.captcha = source["captcha"];
	        this.captcha_id = source["captcha_id"];
	    }
	}
	export class ResetPasswordByCodeRequest {
	    account: string;
	    code: string;
	    new_password: string;
	    captcha: string;
	    captcha_id: string;
	
	    static createFrom(source: any = {}) {
	        return new ResetPasswordByCodeRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.account = source["account"];
	        this.code = source["code"];
	        this.new_password = source["new_password"];
	        this.captcha = source["captcha"];
	        this.captcha_id = source["captcha_id"];
	    }
	}
	export class SendResetCodeRequest {
	    account: string;
	    type: string;
	    captcha: string;
	    captcha_id: string;
	
	    static createFrom(source: any = {}) {
	        return new SendResetCodeRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.account = source["account"];
	        this.type = source["type"];
	        this.captcha = source["captcha"];
	        this.captcha_id = source["captcha_id"];
	    }
	}
	export class SetPasswordAfterApprovalRequest {
	    request_id: number;
	    account: string;
	    new_password: string;
	    captcha: string;
	    captcha_id: string;
	
	    static createFrom(source: any = {}) {
	        return new SetPasswordAfterApprovalRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.request_id = source["request_id"];
	        this.account = source["account"];
	        this.new_password = source["new_password"];
	        this.captcha = source["captcha"];
	        this.captcha_id = source["captcha_id"];
	    }
	}
	export class UpdatePasswordRequest {
	    old_password: string;
	    new_password: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdatePasswordRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.old_password = source["old_password"];
	        this.new_password = source["new_password"];
	    }
	}
	export class UserLoginRequest {
	    account: string;
	    password: string;
	    remember: boolean;
	    captcha: string;
	    captcha_id: string;
	
	    static createFrom(source: any = {}) {
	        return new UserLoginRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.account = source["account"];
	        this.password = source["password"];
	        this.remember = source["remember"];
	        this.captcha = source["captcha"];
	        this.captcha_id = source["captcha_id"];
	    }
	}
	export class UserRegisterRequest {
	    username: string;
	    password: string;
	    email: string;
	    phone: string;
	    machine_code: string;
	    captcha: string;
	    captcha_id: string;
	
	    static createFrom(source: any = {}) {
	        return new UserRegisterRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.username = source["username"];
	        this.password = source["password"];
	        this.email = source["email"];
	        this.phone = source["phone"];
	        this.machine_code = source["machine_code"];
	        this.captcha = source["captcha"];
	        this.captcha_id = source["captcha_id"];
	    }
	}
	export class VerifyContactAndResetRequest {
	    account: string;
	    type: string;
	    machine_code: string;
	    new_password: string;
	    captcha: string;
	    captcha_id: string;
	
	    static createFrom(source: any = {}) {
	        return new VerifyContactAndResetRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.account = source["account"];
	        this.type = source["type"];
	        this.machine_code = source["machine_code"];
	        this.new_password = source["new_password"];
	        this.captcha = source["captcha"];
	        this.captcha_id = source["captcha_id"];
	    }
	}
	export class Version {
	    id: number;
	    // Go type: time
	    created_at: any;
	    // Go type: time
	    updated_at: any;
	    version: string;
	    version_code: number;
	    version_name: string;
	    status: number;
	    description: string;
	    update_content: string;
	    download_url: string;
	    new_version_id: number;
	    is_force_update: boolean;
	    release_date: string;
	    login_bg_type: string;
	    login_bg_url: string;
	    login_bg_color1: string;
	    login_bg_color2: string;
	
	    static createFrom(source: any = {}) {
	        return new Version(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.updated_at = this.convertValues(source["updated_at"], null);
	        this.version = source["version"];
	        this.version_code = source["version_code"];
	        this.version_name = source["version_name"];
	        this.status = source["status"];
	        this.description = source["description"];
	        this.update_content = source["update_content"];
	        this.download_url = source["download_url"];
	        this.new_version_id = source["new_version_id"];
	        this.is_force_update = source["is_force_update"];
	        this.release_date = source["release_date"];
	        this.login_bg_type = source["login_bg_type"];
	        this.login_bg_url = source["login_bg_url"];
	        this.login_bg_color1 = source["login_bg_color1"];
	        this.login_bg_color2 = source["login_bg_color2"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

