ALTER TABLE invitations DROP CONSTRAINT invitations_invited_by_fkey;
ALTER TABLE invitations
  ADD CONSTRAINT invitations_invited_by_membership_fkey
  FOREIGN KEY (tenant_id, invited_by)
  REFERENCES tenant_memberships (tenant_id, user_id);
