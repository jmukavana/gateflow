package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOrganizationIsolationAndCrossTenantAccess(t *testing.T) {
	client := tests.New(t)
	alice := client.Create(factories.User)
	bob := client.Create(factories.User)

	orgA, err := actions.CreateOrganization(client.Context(), &alice, "Alice Org", nil, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}

	// Alice can view her organization
	client.ActingAs(&alice).
		Get(fmt.Sprintf("/organizations/%d", orgA.ID)).
		AssertOK().
		AssertInertia("Organizations/Show")

	// Bob (non-member) gets 404 on Show, Update, Destroy, Switch, Invitations
	client.ActingAs(&bob).
		Get(fmt.Sprintf("/organizations/%d", orgA.ID)).
		AssertNotFound()

	client.ActingAs(&bob).
		Put(fmt.Sprintf("/organizations/%d", orgA.ID), url.Values{"name": {"Hacked"}}).
		AssertNotFound()

	client.ActingAs(&bob).
		Delete(fmt.Sprintf("/organizations/%d", orgA.ID)).
		AssertNotFound()

	client.ActingAs(&bob).
		Post(fmt.Sprintf("/organizations/%d/switch", orgA.ID), nil).
		AssertNotFound()

	client.ActingAs(&bob).
		Post(fmt.Sprintf("/organizations/%d/invitations", orgA.ID), url.Values{
			"email": {"evil@example.com"},
			"role":  {models.RoleAdmin},
		}).
		AssertNotFound()
}

func TestRoleAuthorizationAndPrivilegeEscalationPrevention(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	admin := client.Create(factories.User)
	dev := client.Create(factories.User)

	org, err := actions.CreateOrganization(client.Context(), &owner, "GateFlow Inc", nil, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}

	adminMember := models.OrganizationMember{OrganizationID: org.ID, UserID: admin.ID, Role: models.RoleAdmin}
	devMember := models.OrganizationMember{OrganizationID: org.ID, UserID: dev.ID, Role: models.RoleDeveloper}
	if err := model.Create(client.Context(), &adminMember); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &devMember); err != nil {
		t.Fatal(err)
	}

	// Developer cannot update org, invite members, or delete org
	client.ActingAs(&dev).
		Put(fmt.Sprintf("/organizations/%d", org.ID), url.Values{"name": {"Renamed"}}).
		AssertForbidden()

	client.ActingAs(&dev).
		Delete(fmt.Sprintf("/organizations/%d", org.ID)).
		AssertForbidden()

	client.ActingAs(&dev).
		Post(fmt.Sprintf("/organizations/%d/invitations", org.ID), url.Values{
			"email": {"someone@example.com"},
			"role":  {models.RoleViewer},
		}).
		AssertForbidden()

	// Admin cannot delete org, cannot invite an admin, cannot promote dev to admin/owner
	client.ActingAs(&admin).
		Delete(fmt.Sprintf("/organizations/%d", org.ID)).
		AssertForbidden()

	client.ActingAs(&admin).
		Post(fmt.Sprintf("/organizations/%d/invitations", org.ID), url.Values{
			"email": {"other@example.com"},
			"role":  {models.RoleAdmin},
		}).
		AssertForbidden()

	client.ActingAs(&admin).
		Patch(fmt.Sprintf("/organizations/%d/members/%d", org.ID, devMember.ID), url.Values{
			"role": {models.RoleOwner},
		}).
		AssertForbidden()

	// Admin can promote dev -> developer or demote to viewer
	client.ActingAs(&admin).
		Patch(fmt.Sprintf("/organizations/%d/members/%d", org.ID, devMember.ID), url.Values{
			"role": {models.RoleViewer},
		}).
		AssertRedirect(fmt.Sprintf("/organizations/%d", org.ID))

	client.AssertDatabaseHas("organization_members", db.Values{
		"id":   devMember.ID,
		"role": models.RoleViewer,
	})

	// Owner cannot demote themselves if they are the last owner
	ownerMember, err := models.MembershipFor(client.Context(), org.ID, owner.ID)
	if err != nil || ownerMember == nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).
		Patch(fmt.Sprintf("/organizations/%d/members/%d", org.ID, ownerMember.ID), url.Values{
			"role": {models.RoleAdmin},
		}).
		AssertStatus(422)
}

func TestInvitationCreationAndAcceptance(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	invitee := client.Create(factories.User)

	org, err := actions.CreateOrganization(client.Context(), &owner, "Team Alpha", nil, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}

	_, rawToken, err := actions.CreateInvitation(client.Context(), &org, &owner, invitee.Email, models.RoleDeveloper, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&invitee).
		Post(fmt.Sprintf("/invitations/%s/accept", rawToken), nil).
		AssertRedirect(fmt.Sprintf("/organizations/%d", org.ID))

	client.AssertDatabaseHas("organization_members", db.Values{
		"organization_id": org.ID,
		"user_id":         invitee.ID,
		"role":            models.RoleDeveloper,
	})
}
