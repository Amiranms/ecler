import styles from "./AddTeamMember.module.css";

const AddTeamMemberButtonText = "Invite!";

export default function AddTeamMemberForm() {
  return (
    <div className={styles.inputFormContainer}>
      <input
        className={styles.inputForm}
        type="email"
        name="email"
        id="email"
        required
        placeholder="account@gmail.com"
      />
      <button className={styles.addTeamMemberButton}>
        {AddTeamMemberButtonText}
      </button>
    </div>
  );
}
