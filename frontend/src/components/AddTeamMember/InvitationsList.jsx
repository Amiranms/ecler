import styles from "./AddTeamMember.module.css";
import InvitationsListEntry from "./InvitationsListEntry";

const mockInvites = [
  `Jonh invites you to "botaem vmeste" space`,
  `Igor invites you to "Compilers exam" space`,
  `Anna invites you to "algo section interview" space`,
];

export default function InvitationsList() {
  return (
    <div className={styles.invitations}>
      {mockInvites.map((i) => (
        <InvitationsListEntry> {i} </InvitationsListEntry>
      ))}
    </div>
  );
}
