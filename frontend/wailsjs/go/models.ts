export namespace auth {
	
	export class LoginInput {
	    email: string;
	    password: string;
	
	    static createFrom(source: any = {}) {
	        return new LoginInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.email = source["email"];
	        this.password = source["password"];
	    }
	}
	export class RegisterInput {
	    organizationName: string;
	    email: string;
	    password: string;
	    fullName: string;
	
	    static createFrom(source: any = {}) {
	        return new RegisterInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.organizationName = source["organizationName"];
	        this.email = source["email"];
	        this.password = source["password"];
	        this.fullName = source["fullName"];
	    }
	}

}

export namespace entities {
	
	export class CreateRelationshipInput {
	    environmentId: string;
	    fromEntityId: string;
	    toEntityId: string;
	    type: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateRelationshipInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.environmentId = source["environmentId"];
	        this.fromEntityId = source["fromEntityId"];
	        this.toEntityId = source["toEntityId"];
	        this.type = source["type"];
	    }
	}
	export class UpsertInput {
	    environmentId: string;
	    type: string;
	    name: string;
	    ownerTeam?: string;
	    metadataJson: string;
	    healthCheckUrl?: string;
	
	    static createFrom(source: any = {}) {
	        return new UpsertInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.environmentId = source["environmentId"];
	        this.type = source["type"];
	        this.name = source["name"];
	        this.ownerTeam = source["ownerTeam"];
	        this.metadataJson = source["metadataJson"];
	        this.healthCheckUrl = source["healthCheckUrl"];
	    }
	}

}

export namespace environments {
	
	export class CreateInput {
	    organizationId: string;
	    name: string;
	    description?: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.organizationId = source["organizationId"];
	        this.name = source["name"];
	        this.description = source["description"];
	    }
	}
	export class UpdateInput {
	    name: string;
	    description?: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.status = source["status"];
	    }
	}

}

export namespace models {
	
	export class Entity {
	    id: string;
	    environmentId: string;
	    type: string;
	    name: string;
	    status: string;
	    ownerTeam?: string;
	    metadataJson: string;
	    healthCheckUrl?: string;
	    healthCheckMethod?: string;
	    healthCheckHeadersJson: string;
	    healthCheckExpectedStatus?: number;
	    lastHealthCheckAt?: string;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Entity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.environmentId = source["environmentId"];
	        this.type = source["type"];
	        this.name = source["name"];
	        this.status = source["status"];
	        this.ownerTeam = source["ownerTeam"];
	        this.metadataJson = source["metadataJson"];
	        this.healthCheckUrl = source["healthCheckUrl"];
	        this.healthCheckMethod = source["healthCheckMethod"];
	        this.healthCheckHeadersJson = source["healthCheckHeadersJson"];
	        this.healthCheckExpectedStatus = source["healthCheckExpectedStatus"];
	        this.lastHealthCheckAt = source["lastHealthCheckAt"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class Environment {
	    id: string;
	    organizationId: string;
	    name: string;
	    description?: string;
	    status: string;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Environment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.organizationId = source["organizationId"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.status = source["status"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class Organization {
	    id: string;
	    name: string;
	    website?: string;
	    ownerId?: string;
	    stripeCustomerId?: string;
	    stripeSubscriptionId?: string;
	    billingPlanId?: string;
	    subscriptionStatus: string;
	    trialEndsAt?: string;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Organization(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.website = source["website"];
	        this.ownerId = source["ownerId"];
	        this.stripeCustomerId = source["stripeCustomerId"];
	        this.stripeSubscriptionId = source["stripeSubscriptionId"];
	        this.billingPlanId = source["billingPlanId"];
	        this.subscriptionStatus = source["subscriptionStatus"];
	        this.trialEndsAt = source["trialEndsAt"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class PayableAccount {
	    id: string;
	    organizationId: string;
	    name: string;
	    recurrence: string;
	    dueDay?: number;
	    dueMonth?: number;
	    dueDate?: string;
	    amountMode: string;
	    amountCents: number;
	    currency: string;
	    category?: string;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new PayableAccount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.organizationId = source["organizationId"];
	        this.name = source["name"];
	        this.recurrence = source["recurrence"];
	        this.dueDay = source["dueDay"];
	        this.dueMonth = source["dueMonth"];
	        this.dueDate = source["dueDate"];
	        this.amountMode = source["amountMode"];
	        this.amountCents = source["amountCents"];
	        this.currency = source["currency"];
	        this.category = source["category"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class Relationship {
	    id: string;
	    environmentId: string;
	    fromEntityId: string;
	    toEntityId: string;
	    type: string;
	    metadataJson: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Relationship(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.environmentId = source["environmentId"];
	        this.fromEntityId = source["fromEntityId"];
	        this.toEntityId = source["toEntityId"];
	        this.type = source["type"];
	        this.metadataJson = source["metadataJson"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class User {
	    id: string;
	    organizationId: string;
	    email: string;
	    fullName: string;
	    phone?: string;
	    address?: string;
	    timezone: string;
	    locale: string;
	    bio?: string;
	    githubUsername?: string;
	    role: string;
	    dashboardDefaultsJson: string;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new User(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.organizationId = source["organizationId"];
	        this.email = source["email"];
	        this.fullName = source["fullName"];
	        this.phone = source["phone"];
	        this.address = source["address"];
	        this.timezone = source["timezone"];
	        this.locale = source["locale"];
	        this.bio = source["bio"];
	        this.githubUsername = source["githubUsername"];
	        this.role = source["role"];
	        this.dashboardDefaultsJson = source["dashboardDefaultsJson"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}

}

export namespace organizations {
	
	export class UpdateInput {
	    name: string;
	    website?: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.website = source["website"];
	    }
	}

}

export namespace payables {
	
	export class CreateAccountInput {
	    organizationId: string;
	    name: string;
	    recurrence: string;
	    dueDay?: number;
	    dueMonth?: number;
	    dueDate?: string;
	    amountMode: string;
	    amountCents: number;
	    currency: string;
	    category?: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateAccountInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.organizationId = source["organizationId"];
	        this.name = source["name"];
	        this.recurrence = source["recurrence"];
	        this.dueDay = source["dueDay"];
	        this.dueMonth = source["dueMonth"];
	        this.dueDate = source["dueDate"];
	        this.amountMode = source["amountMode"];
	        this.amountCents = source["amountCents"];
	        this.currency = source["currency"];
	        this.category = source["category"];
	    }
	}
	export class EntryWithAccount {
	    id: string;
	    accountId: string;
	    period: string;
	    amountCents: number;
	    dueDate: string;
	    status: string;
	    paidAt?: string;
	    createdAt: string;
	    updatedAt: string;
	    accountName: string;
	    accountCategory?: string;
	    accountCurrency: string;
	
	    static createFrom(source: any = {}) {
	        return new EntryWithAccount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.accountId = source["accountId"];
	        this.period = source["period"];
	        this.amountCents = source["amountCents"];
	        this.dueDate = source["dueDate"];
	        this.status = source["status"];
	        this.paidAt = source["paidAt"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.accountName = source["accountName"];
	        this.accountCategory = source["accountCategory"];
	        this.accountCurrency = source["accountCurrency"];
	    }
	}

}

