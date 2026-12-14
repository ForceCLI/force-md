package queue

import "testing"

func TestAddMembersToQueueWithoutMembers(t *testing.T) {
	q := &Queue{}
	if err := q.AddUser("someone@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := q.AddRole("CEO"); err != nil {
		t.Fatal(err)
	}
	if err := q.AddPublicGroup("Support"); err != nil {
		t.Fatal(err)
	}
	if err := q.AddRoleAndSubordinate("COO"); err != nil {
		t.Fatal(err)
	}
	if q.QueueMembers == nil || len(q.QueueMembers.Users.User) != 1 || len(q.QueueMembers.Roles.Role) != 1 ||
		len(q.QueueMembers.PublicGroups.PublicGroup) != 1 || len(q.QueueMembers.RoleAndSubordinates.RoleAndSubordinate) != 1 {
		t.Fatalf("members not added: %+v", q.QueueMembers)
	}
	if err := q.AddUser("someone@example.com"); err != MemberExistsError {
		t.Errorf("adding a member twice: err = %v, want MemberExistsError", err)
	}
}

func TestAddSobjectLeavesMembersAlone(t *testing.T) {
	q := &Queue{}
	if err := q.AddSobject("Case"); err != nil {
		t.Fatal(err)
	}
	if q.QueueMembers != nil {
		t.Errorf("AddSobject added members: %+v", q.QueueMembers)
	}
	if len(q.QueueSobject) != 1 || q.QueueSobject[0].SobjectType != "Case" {
		t.Errorf("QueueSobject = %+v, want Case", q.QueueSobject)
	}
	if err := q.AddSobject("Case"); err != SobjectExistsError {
		t.Errorf("adding an sobject twice: err = %v, want SobjectExistsError", err)
	}
}
