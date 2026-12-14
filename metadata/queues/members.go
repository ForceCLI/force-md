package queue

import (
	"github.com/pkg/errors"
)

var MemberExistsError = errors.New("member already exists")
var SobjectExistsError = errors.New("sobject already exists")

// members returns the queue's members, adding an empty member list to a queue
// that has none.
func (q *Queue) members() *QueueMembers {
	if q.QueueMembers == nil {
		q.QueueMembers = &QueueMembers{}
	}
	return q.QueueMembers
}

func (q *Queue) AddRole(memberName string) error {
	if q.members().Roles == nil {
		q.members().Roles = &Roles{}
	}
	for _, c := range q.members().Roles.Role {
		if c == memberName {
			return MemberExistsError
		}
	}
	q.members().Roles.Role = append(q.members().Roles.Role, memberName)
	q.members().Roles.Tidy()
	return nil
}

func (q *Queue) AddRoleAndSubordinate(memberName string) error {
	if q.members().RoleAndSubordinates == nil {
		q.members().RoleAndSubordinates = &RoleAndSubordinates{}
	}
	for _, c := range q.members().RoleAndSubordinates.RoleAndSubordinate {
		if c == memberName {
			return MemberExistsError
		}
	}
	q.members().RoleAndSubordinates.RoleAndSubordinate = append(q.members().RoleAndSubordinates.RoleAndSubordinate, memberName)
	q.members().RoleAndSubordinates.Tidy()
	return nil
}

func (q *Queue) AddPublicGroup(memberName string) error {
	if q.members().PublicGroups == nil {
		q.members().PublicGroups = &PublicGroups{}
	}
	for _, c := range q.members().PublicGroups.PublicGroup {
		if c == memberName {
			return MemberExistsError
		}
	}
	q.members().PublicGroups.PublicGroup = append(q.members().PublicGroups.PublicGroup, memberName)
	q.members().PublicGroups.Tidy()
	return nil
}

func (q *Queue) AddUser(memberName string) error {
	if q.members().Users == nil {
		q.members().Users = &Users{}
	}
	for _, c := range q.members().Users.User {
		if c == memberName {
			return MemberExistsError
		}
	}
	q.members().Users.User = append(q.members().Users.User, memberName)
	q.members().Users.Tidy()
	return nil
}

func (q *Queue) AddSobject(sobject string) error {
	for _, c := range q.QueueSobject {
		if c.SobjectType == sobject {
			return SobjectExistsError
		}
	}
	q.QueueSobject = append(q.QueueSobject, SobjectType{SobjectType: sobject})
	q.QueueSobject.Tidy()
	return nil
}
