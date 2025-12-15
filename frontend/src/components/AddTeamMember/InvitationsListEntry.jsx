import styles from "./AddTeamMember.module.css";

const AcceptButtonSrc = "/accept-invite-button.png";

export default function InvitationsListEntry({ children }) {
  return (
    <div className={styles.invite}>
      <div className={styles.inviteMessage}> {children} </div>
      <button className={styles.acceptDeclineInviteButton}>
        <img src={AcceptButtonSrc} />
      </button>
      <button className={styles.acceptDeclineInviteButton}>
        <img src="/decline-invite-button.png" />
      </button>
    </div>
  );
}
