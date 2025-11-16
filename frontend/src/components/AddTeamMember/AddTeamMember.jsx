import styles from "./AddTeamMember.module.css";

const mockInvites = [
  `Jonh invites you to "botaem vmeste" space`,
  `Igor invites you to "Compilers exam" space`,
  `Anna invites you to "algo section interview" space`,
];

export default function AddTeamMember() {
  return (
    <div className={styles.container}>
      <div className={styles.inputFormContainer}>
        <input
          className={styles.inputForm}
          type="email"
          name="email"
          id="email"
          required
          placeholder="account@gmail.com"
        />
        <button className={styles.addTeamMemberButton}> Invite! </button>
      </div>
      <div className={styles.invitations}>
        <div className={styles.invite}>
          <div className={styles.inviteMessage}> {mockInvites[0]} </div>
          <button className={styles.acceptDeclineInviteButton}>
            <img src="/accept-invite-button.png" />
          </button>
          <button className={styles.acceptDeclineInviteButton}>
            <img src="/decline-invite-button.png" />
          </button>
        </div>
        <div className={styles.invite}>
          <div className={styles.inviteMessage}> {mockInvites[1]} </div>
          <button className={styles.acceptDeclineInviteButton}>
            <img src="/accept-invite-button.png" />
          </button>
          <button className={styles.acceptDeclineInviteButton}>
            <img src="/decline-invite-button.png" />
          </button>
        </div>
        <div className={styles.invite}>
          <div className={styles.inviteMessage}> {mockInvites[2]} </div>
          <button className={styles.acceptDeclineInviteButton}>
            <img src="/accept-invite-button.png" />
          </button>
          <button className={styles.acceptDeclineInviteButton}>
            <img src="/decline-invite-button.png" />
          </button>
        </div>
      </div>
    </div>
  );
}
